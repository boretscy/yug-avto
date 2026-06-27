package cis

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/yugavto/apps/pkg/autocrm"
)

type SyncResult struct {
	Total   int
	OK      int
	Errors  int
	Timeouts int
	UpdatedImages int
}

const syncWorkers = 10

func (s *Service) syncVehicles(ids []int, typeID int) *SyncResult {
	result := &SyncResult{Total: len(ids)}
	idsCh := make(chan int, len(ids))
	for _, id := range ids {
		idsCh <- id
	}
	close(idsCh)

	var mu sync.Mutex
	var wg sync.WaitGroup

	for range syncWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range idsCh {
				start := time.Now()
				err := s.SyncVehicleDetail(id, typeID)

				mu.Lock()
				if err != nil {
					if time.Since(start) > 9*time.Second {
						result.Timeouts++
					} else {
						result.Errors++
					}
					log.Printf("vehicle %d error: %v", id, err)
				} else {
					result.OK++
				}
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return result
}

func (s *Service) SyncNewVehicles() (*SyncResult, error) {
	log.Println("=== CIS new vehicles sync start ===")

	if err := s.ClearCronTable(); err != nil {
		return nil, err
	}

	log.Println("cron table truncated")

	brands, err := s.crm.GetBrands()
	if err != nil {
		return nil, err
	}

	brandCount := len(brands.Items)

	var allVehicles []int
	page := 1
	for {
		resp, err := s.crm.GetVehiclesList("new", page)
		if err != nil {
			return nil, err
		}
		metaInfo := "no meta"
		if resp.Meta != nil {
			metaInfo = fmt.Sprintf("page %d/%d, total %d", page, resp.Meta.PageCount, resp.Meta.TotalCount)
		}
		log.Printf("fetched page %d: %d items, %s", page, len(resp.Items), metaInfo)
		for _, v := range resp.Items {
			if v.Dealership != nil && v.Dealership.ID == 1514 {
				continue
			}
			allVehicles = append(allVehicles, v.ID)
		}
		if resp.Meta == nil || page >= resp.Meta.PageCount {
			break
		}
		page++
	}

	log.Printf("new vehicles list done: %d IDs, %d brands", len(allVehicles), brandCount)

	result := s.syncVehicles(allVehicles, 1)

	log.Printf("new vehicles done: %d ok, %d err, %d timeout", result.OK, result.Errors, result.Timeouts)
	return result, nil
}

func (s *Service) SyncUsedDealerships() error {
	var dealerships []struct {
		Code int `db:"code"`
	}
	if err := s.db.Select(&dealerships, "SELECT code FROM yapps_app_cis_dealerships WHERE type_id = 2"); err != nil {
		return err
	}
	log.Printf("found %d used dealerships", len(dealerships))
	return nil
}

func (s *Service) SyncUsedVehicles() (*SyncResult, error) {
	log.Println("=== CIS used vehicles sync start ===")

	cron, _ := s.TableNames()

	var existing int
	s.db.Get(&existing, "SELECT COUNT(*) FROM "+cron+" WHERE type_id = 1")
	if existing == 0 {
		log.Println("no new vehicles yet, delaying used sync")
		return &SyncResult{}, nil
	}

	var allVehicles []int
	page := 1
	var fetchErr error
	for {
		var resp *autocrm.VehiclesPage
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				log.Printf("retry used page %d, attempt %d", page, attempt+1)
				time.Sleep(2 * time.Second)
			}
			resp, err = s.crm.GetVehiclesListTimeout("used", page, 120*time.Second)
			if err == nil {
				break
			}
			log.Printf("used vehicles list error (page %d, attempt %d): %v", page, attempt+1, err)
		}
		if err != nil {
			fetchErr = err
			log.Printf("used vehicles list error: giving up page %d: %v", page, err)
			break
		}
		metaInfo := "no meta"
		if resp.Meta != nil {
			metaInfo = fmt.Sprintf("page %d/%d, total %d", page, resp.Meta.PageCount, resp.Meta.TotalCount)
		}
		log.Printf("used page %d: %d items, %s", page, len(resp.Items), metaInfo)
		for _, v := range resp.Items {
			allVehicles = append(allVehicles, v.ID)
		}

		if resp.Meta == nil || page >= resp.Meta.PageCount {
			break
		}
		page++
	}

	log.Printf("fetched %d used vehicle IDs", len(allVehicles))

	result := s.syncVehicles(allVehicles, 2)

	// Delete used vehicles that are no longer in the API response
	// Only delete if all pages were fetched successfully
	if len(allVehicles) > 0 && fetchErr == nil {
		phs := make([]string, len(allVehicles))
		args := make([]interface{}, len(allVehicles))
		for i, id := range allVehicles {
			phs[i] = "?"
			args[i] = id
		}
		q := fmt.Sprintf("DELETE FROM %s WHERE type_id = 2 AND ext_id NOT IN (%s)", cron, strings.Join(phs, ","))
		del, err := s.db.Exec(q, args...)
		if err != nil {
			log.Printf("delete sold used vehicles error: %v", err)
		} else {
			n, _ := del.RowsAffected()
			if n > 0 {
				log.Printf("deleted %d sold used vehicles", n)
			}
		}
	}

	log.Printf("used vehicles done: %d total, %d ok, %d err, %d timeout",
		result.Total, result.OK, result.Errors, result.Timeouts)
	return result, nil
}

func (s *Service) FullSync() error {
	start := time.Now()

	if err := s.Init(); err != nil {
		return err
	}

	if err := s.SyncBrands("new"); err != nil {
		return err
	}
	log.Println("brands synced")

	brands, _ := s.crm.GetBrands()
	for _, b := range brands.Items {
		if err := s.SyncModels(b.ID, "new"); err != nil {
			return err
		}
	}
	log.Println("models synced")

	newResult, err := s.SyncNewVehicles()
	if err != nil {
		return err
	}
	log.Printf("new result: %+v", newResult)

	usedResult, err := s.SyncUsedVehicles()
	if err != nil {
		return err
	}
	log.Printf("used result: %+v", usedResult)

	ok, err := s.IsOK()
	if err != nil {
		return err
	}
	if ok {
		if err := s.ToggleTables(); err != nil {
			return err
		}
		log.Println("tables toggled")
	}

	log.Printf("full sync completed in %v", time.Since(start))
	return nil
}
