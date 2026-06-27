package cis

import (
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/image/draw"

	"github.com/yugavto/apps/internal/orientation"
	"github.com/yugavto/apps/pkg/autocrm"
)

const (
	imgFullWidth     = 634
	imgFullHeight    = 500
	imgPreviewWidth  = 307
	imgPreviewHeight = 236
	imagesBatchSize  = 5000
	imagesWorkers    = 10
)

func (s *Service) ProcessImages() error {
	prodTable := s.apiTable()

	var extIDs []int
	err := s.db.Select(&extIDs, fmt.Sprintf(`
		SELECT v.ext_id FROM %s v
		LEFT JOIN yapps_app_cis_images i ON i.ext_id = v.ext_id
			AND i.preview LIKE ?
		WHERE (v.update_images = 1 OR v.use_internal_images = 0)
			AND v.raw IS NOT NULL AND v.raw != ''
		GROUP BY v.ext_id
		HAVING COUNT(i.id) = 0 OR MAX(v.update_images) = 1
		LIMIT ?
	`, prodTable), s.imageBaseURL+"%", imagesBatchSize)
	if err != nil {
		return fmt.Errorf("query vehicles needing images: %w", err)
	}

	if len(extIDs) == 0 {
		return nil
	}

	log.Printf("processing images for %d vehicles with %d workers", len(extIDs), imagesWorkers)

	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	extIDCh := make(chan int, len(extIDs))
	for _, id := range extIDs {
		extIDCh <- id
	}
	close(extIDCh)

	var wg sync.WaitGroup
	var processed atomic.Int32
	var errCount atomic.Int32

	for range imagesWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for extID := range extIDCh {
				if err := s.processVehicleImages(client, extID, prodTable); err != nil {
					log.Printf("images: vehicle %d: %v", extID, err)
					errCount.Add(1)
				} else {
					processed.Add(1)
				}
			}
		}()
	}

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			p := processed.Load()
			log.Printf("images: %d/%d processed (%d errors)", p, len(extIDs), errCount.Load())
			if p >= int32(len(extIDs)) {
				return
			}
		}
	}()

	wg.Wait()
	log.Printf("images: done %d/%d (%d errors)", processed.Load(), len(extIDs), errCount.Load())
	return nil
}

type imageDownload struct {
	K          int
	FullPath   string
	SmPath     string
	FullURL    string
	PreviewURL string
	DetailMD5  string
	PreviewMD5 string
}

func (s *Service) processVehicleImages(client *http.Client, extID int, table string) error {
	var rawJSON string
	if err := s.db.Get(&rawJSON, fmt.Sprintf("SELECT raw FROM %s WHERE ext_id = ?", table), extID); err != nil {
		return fmt.Errorf("get raw: %w", err)
	}

	var raw autocrm.VehicleRaw
	if err := json.Unmarshal([]byte(rawJSON), &raw); err != nil {
		return fmt.Errorf("unmarshal raw: %w", err)
	}

	if len(raw.Images) == 0 {
		detail, err := s.crm.GetVehicleDetail(extID)
		if err == nil && len(detail.Images) > 0 {
			log.Printf("images: vehicle %d: list had no images, fetched %d from detail", extID, len(detail.Images))
			raw = *detail
		}
	}

	vehDir := filepath.Join(s.uploadDir, "vehicles", strconv.Itoa(extID))
	smDir := filepath.Join(vehDir, "sm")

	if err := os.MkdirAll(smDir, 0755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	// Stage 1: download all images to disk before touching the DB
	var downloaded []imageDownload
	for k, img := range raw.Images {
		filename := fmt.Sprintf("%02d.jpg", k)

		fullURL := img.PreviewLarge
		if fullURL == "" {
			fullURL = img.Full
		}
		if fullURL == "" {
			continue
		}

		useOrientation := s.orient

		previewURL := img.PreviewSmall
		previewFromOriginal := false
		if previewURL == "" {
			previewURL = img.PreviewLarge
			previewFromOriginal = true
		}
		if previewURL == "" {
			previewURL = img.Full
			previewFromOriginal = true
		}
		if previewURL == "" {
			continue
		}

		fullPath := filepath.Join(vehDir, filename)
		smPath := filepath.Join(smDir, filename)

		d := imageDownload{K: k, FullPath: fullPath, SmPath: smPath, FullURL: fullURL, PreviewURL: previewURL}

		if err := downloadResizeSave(client, fullURL, fullPath, imgFullWidth, imgFullHeight, useOrientation); err != nil {
			log.Printf("full resize %d img %d: %v", extID, k, err)
		} else {
			d.DetailMD5 = fileMD5(fullPath)
		}

		var orientPreview *orientation.Detector
		if previewFromOriginal {
			orientPreview = useOrientation
		}
		if err := downloadResizeSave(client, previewURL, smPath, imgPreviewWidth, imgPreviewHeight, orientPreview); err != nil {
			log.Printf("preview resize %d img %d: %v", extID, k, err)
		} else {
			d.PreviewMD5 = fileMD5(smPath)
		}

		if d.DetailMD5 != "" || d.PreviewMD5 != "" {
			downloaded = append(downloaded, d)
		}
	}

	// If no images downloaded successfully, keep existing ones and return
	if len(downloaded) == 0 {
		if len(raw.Images) == 0 {
			// Vehicle has no images at all — mark as done to avoid re-processing
			s.db.Exec(fmt.Sprintf("UPDATE %s SET use_internal_images = 1, update_images = 0 WHERE ext_id = ?", table), extID)
		}
		return fmt.Errorf("no images downloaded for %d, existing images preserved", extID)
	}

	// Stage 2: atomically swap — delete old DB rows, insert new ones
	s.db.Exec("DELETE FROM yapps_app_cis_images WHERE ext_id = ?", extID)
	for _, d := range downloaded {
		detailURL := fmt.Sprintf("%s/upload/Cis/vehicles/%d/%02d.jpg?%s", s.imageBaseURL, extID, d.K, d.DetailMD5)
		previewURL := fmt.Sprintf("%s/upload/Cis/vehicles/%d/sm/%02d.jpg?%s", s.imageBaseURL, extID, d.K, d.PreviewMD5)

		if _, err := s.db.Exec(
			"INSERT INTO yapps_app_cis_images (ext_id, detail, preview, number) VALUES (?, ?, ?, ?)",
			extID, detailURL, previewURL, d.K,
		); err != nil {
			log.Printf("insert image %d for %d: %v", d.K, extID, err)
		}
	}

	// Stage 3: mark as processed
	if _, err := s.db.Exec(
		fmt.Sprintf("UPDATE %s SET use_internal_images = 1, update_images = 0 WHERE ext_id = ?", table),
		extID,
	); err != nil {
		return fmt.Errorf("update flags: %w", err)
	}

	return nil
}

func downloadResizeSave(client *http.Client, url, savePath string, maxW, maxH int, orient *orientation.Detector) error {
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: status %d", resp.StatusCode)
	}

	src, _, err := image.Decode(resp.Body)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	if orient != nil {
		corrected, deg, err := orient.CorrectRotation(src)
		if err == nil && deg != 0 {
			src = corrected
			log.Printf("orientation: corrected %d° for %s", deg, savePath)
		} else if err != nil {
			log.Printf("orientation: skip %s (%v)", savePath, err)
		}
	}

	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	var intW, intH int
	var cropX, cropY int

	if srcW*maxH >= srcH*maxW {
		intH = maxH
		intW = srcW * maxH / srcH
		cropX = (intW - maxW) / 2
		cropY = 0
	} else {
		intW = maxW
		intH = srcH * maxW / srcW
		cropX = 0
		cropY = (intH - maxH) / 2
	}

	intermediate := image.NewRGBA(image.Rect(0, 0, intW, intH))
	draw.ApproxBiLinear.Scale(intermediate, intermediate.Bounds(), src, srcBounds, draw.Over, nil)

	cropped := intermediate.SubImage(image.Rect(cropX, cropY, cropX+maxW, cropY+maxH))

	f, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer f.Close()

	if err := jpeg.Encode(f, cropped, &jpeg.Options{Quality: 95}); err != nil {
		return fmt.Errorf("encode jpeg: %w", err)
	}

	return nil
}

func fileMD5(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	h := md5.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}
