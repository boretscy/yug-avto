package cis

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/yugavto/apps/pkg/autocrm"
)

func (s *Service) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/api/v1/cis/brands", s.handleBrands).Methods("GET")
	r.HandleFunc("/api/v1/cis/models", s.handleModels).Methods("GET")
	r.HandleFunc("/api/v1/cis/vehicles", s.handleVehicles).Methods("GET")
	r.HandleFunc("/api/v1/cis/vehicle/{id}", s.handleVehicle).Methods("GET")
	r.HandleFunc("/api/v1/cis/filter", s.handleFilter).Methods("GET")
	r.HandleFunc("/api/v1/cis/sync", s.handleSync).Methods("POST")
	r.HandleFunc("/api/v1/cis/search", s.handleSearch).Methods("GET", "POST")
	r.HandleFunc("/api/v1/cis/random", s.handleRandom).Methods("GET")
}

func (s *Service) handleBrands(w http.ResponseWriter, r *http.Request) {
	section := r.URL.Query().Get("type")
	table := s.apiTable()

	typeID := 0
	if section == "new" {
		typeID = 1
	} else if section == "used" {
		typeID = 2
	}

	where := ""
	args := []interface{}{}
	if typeID > 0 {
		where = "WHERE v.type_id = ?"
		args = append(args, typeID)
	}

	type brandWithStats struct {
		Code     string  `db:"code"`
		Name     string  `db:"name"`
		RuName   string  `db:"ru_name"`
		Vehicles int     `db:"vehicles"`
		Min      float64 `db:"min"`
		Max      float64 `db:"max"`
	}

	var brands []brandWithStats
	err := s.db.Select(&brands, fmt.Sprintf(`
		SELECT b.code, b.name, COALESCE(b.ru_name,'') AS ru_name,
			COUNT(*) AS vehicles,
			COALESCE(MIN(v.price),0) AS min,
			COALESCE(MAX(v.price),0) AS max
		FROM %s v
		JOIN yapps_app_cis_brands b ON b.id = v.brand_id
		%s
		GROUP BY b.id
		ORDER BY b.name
	`, table, where), args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if brands == nil {
		brands = []brandWithStats{}
	}

	out := make([]map[string]interface{}, 0, len(brands))
	for _, b := range brands {
		path := "/cars/new/" + b.Code
		if typeID == 2 {
			path = "/cars/used/" + b.Code
		}
		out = append(out, map[string]interface{}{
			"code":    b.Code,
			"name":    b.Name,
			"vehicles": b.Vehicles,
			"min":     b.Min,
			"max":     b.Max,
			"path":    path,
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"dropLists": map[string]interface{}{
			"brands": out,
		},
	})
}

func (s *Service) handleModels(w http.ResponseWriter, r *http.Request) {
	brandCode := r.URL.Query().Get("brand")
	section := r.URL.Query().Get("type")

	modelTable := "yapps_app_cis_models_new"
	if section == "used" {
		modelTable = "yapps_app_cis_models_used"
	}

	var models []struct {
		ID       int            `db:"id" json:"id"`
		Code     string         `db:"code" json:"code"`
		Name     string         `db:"name" json:"name"`
		RuName   string         `db:"ru_name" json:"ru_name"`
		Image    sql.NullString `db:"image" json:"-"`
		ImageStr string         `json:"image,omitempty"`
	}

	query := `SELECT m.id, m.code, m.name, m.ru_name, m.image
		FROM ` + modelTable + ` m
		JOIN yapps_app_cis_brands b ON b.id = m.brand_id
		WHERE b.code = ? ORDER BY m.name`
	err := s.db.Select(&models, query, brandCode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for i := range models {
		if models[i].Image.Valid {
			models[i].ImageStr = models[i].Image.String
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"items": models})
}

func parseFilter(r *http.Request) VehicleFilter {
	q := r.URL.Query()
	f := VehicleFilter{
		TypeID:       parseIntQuery(q.Get("type")),
		Brand:        splitQuery(q.Get("brand")),
		NotBrand:     splitQuery(q.Get("!brand")),
		Model:        splitQuery(q.Get("model")),
		NotModel:     splitQuery(q.Get("!model")),
		Transmission: q.Get("transmission"),
		Engine:       q.Get("engine"),
		Drive:        q.Get("drive"),
		Body:         splitQuery(q.Get("body")),
		Color:        q.Get("color"),
		PriceFrom:    parseFloatQuery(q.Get("price_from")),
		PriceTo:      parseFloatQuery(q.Get("price_to")),
		YearFrom:     parseIntQuery(q.Get("year_from")),
		YearTo:       parseIntQuery(q.Get("year_to")),
		VolumeFrom:   parseIntQuery(q.Get("volume_from")),
		VolumeTo:     parseIntQuery(q.Get("volume_to")),
		PowerFrom:    parseIntQuery(q.Get("power_from")),
		PowerTo:      parseIntQuery(q.Get("power_to")),
		MileageTo:    parseIntQuery(q.Get("mileage_to")),
		Tag:          q.Get("tag"),
		Sort:         q.Get("sort"),
		Page:         parseIntQuery(q.Get("page")),
		PerPage:      parseIntQuery(q.Get("perpage")),
		Limit:        parseIntQuery(q.Get("limit")),
	}
	return f
}

func (s *Service) handleVehicles(w http.ResponseWriter, r *http.Request) {
	f := parseFilter(r)
	q := r.URL.Query()

	typeID := 1
	if q.Get("type") == "used" {
		typeID = 2
	}
	f.TypeID = typeID
	alias := expandFilterBrands(&f, typeID)

	// Parse dealership param
	if ds := q.Get("dealership"); ds != "" {
		for _, slug := range splitQuery(ds) {
			id, err := strconv.Atoi(slug)
			if err == nil {
				f.Dealership = append(f.Dealership, id)
			} else {
				var row struct{ Code int `db:"code"` }
				if err := s.db.Get(&row, "SELECT code FROM yapps_app_cis_dealerships WHERE url = ?", slug); err == nil {
					f.Dealership = append(f.Dealership, row.Code)
				}
			}
		}
	}

	query, args, err := s.BuildVehicleQuery(f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var rows []VehicleRow
	err = s.db.Select(&rows, query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if rows == nil {
		rows = []VehicleRow{}
	}

	// Query images
	extIDs := make([]string, len(rows))
	for i, r := range rows {
		extIDs[i] = strconv.Itoa(r.ExtID)
	}
	imagesByVehicle := s.queryImages(extIDs)

	// Build items
	items := make([]VehicleFull, 0, len(rows))
	for _, v := range rows {
		imgs := imagesByVehicle[v.ExtID]
		if imgs == nil {
			imgs = []ImageResp{}
		}
		item := s.rowToVehicleFull(&v, typeID, imgs)
		item.Images = normalizeImages(item.Images)
		items = append(items, item)
	}

	totalCount, _ := s.CountVehicles(f)

	// Tag availability flags
	discountF := f
	discountF.Tag = "discount"
	hasDiscount, _ := s.CountVehicles(discountF)

	instockF := f
	instockF.Tag = "instock"
	hasInStock, _ := s.CountVehicles(instockF)

	onwayF := f
	onwayF.Tag = "onway"
	hasOnWay, _ := s.CountVehicles(onwayF)

	// Build meta — restore original brand code for level detection
	if alias != nil {
		f.Brand = []string{r.URL.Query().Get("brand")}
	}
	meta := s.buildCatalogMeta(r, typeID, f, totalCount)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"items":       items,
		"totalCount":  totalCount,
		"Discount":    hasDiscount > 0,
		"InStock":     hasInStock > 0,
		"OnWay":       hasOnWay > 0,
		"meta":        meta,
	})
}

func (s *Service) queryImages(extIDs []string) map[int][]ImageResp {
	imagesByVehicle := make(map[int][]ImageResp)
	if len(extIDs) == 0 {
		return imagesByVehicle
	}
	var dbImages []struct {
		ExtID   int    `db:"ext_id"`
		Detail  string `db:"detail"`
		Preview string `db:"preview"`
		Number  int    `db:"number"`
	}
	in := make([]string, len(extIDs))
	for i := range extIDs {
		in[i] = "?"
	}
	args := make([]interface{}, len(extIDs))
	for i := range extIDs {
		args[i] = extIDs[i]
	}
	s.db.Select(&dbImages, fmt.Sprintf(`
		SELECT ext_id, detail, preview, number FROM yapps_app_cis_images
		WHERE ext_id IN (%s)
		ORDER BY number ASC
	`, strings.Join(in, ",")), args...)
	for _, img := range dbImages {
		imagesByVehicle[img.ExtID] = append(imagesByVehicle[img.ExtID], ImageResp{
			ID:           strconv.Itoa(img.ExtID),
			Detail:       img.Detail,
			Preview:      img.Preview,
			PreviewLarge: img.Detail,
			Big:          img.Detail,
			Thumb:        img.Preview,
		})
	}
	return imagesByVehicle
}

type vehicleDetailRow struct {
	VehicleRow
}

func (s *Service) handleVehicle(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	table := s.apiTable()

	var row vehicleDetailRow

	err := s.db.Get(&row, fmt.Sprintf(`
		SELECT v.*,
			b.code AS brand_code,
			COALESCE(b.name,'') AS brand_name,
			COALESCE(b.ru_name,'') AS brand_ru_name,
			COALESCE(mn.code, mu.code, '') AS model_code,
			COALESCE(mn.name, mu.name, '') AS model_name,
			COALESCE(mn.ru_name, mu.ru_name, '') AS model_ru_name,
			COALESCE(mn.image, mu.image, '') AS model_image
		FROM %s v
		LEFT JOIN yapps_app_cis_brands b ON b.id = v.brand_id
		LEFT JOIN yapps_app_cis_models_new mn ON mn.id = v.model_id AND v.type_id = 1
		LEFT JOIN yapps_app_cis_models_used mu ON mu.id = v.model_id AND v.type_id = 2
		WHERE v.ext_id = ?
		LIMIT 1
	`, table), id)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	typeID := row.TypeID

	// Query images
	extIDs := []string{id}
	imagesByVehicle := s.queryImages(extIDs)
	imgs := imagesByVehicle[row.ExtID]
	if imgs == nil {
		imgs = []ImageResp{}
	}

	// Build base vehicle
	vf := s.rowToVehicleFull(&row.VehicleRow, typeID, imgs)

	// Build response with detail fields
	resp := map[string]interface{}{
		"id":         row.ExtID,
		"ext_id":     row.ExtID,
		"type":       "vehicle",
		"entity":     map[int]string{1: "new", 2: "used"}[typeID],
		"is_used":    typeID == 2,

		"brand":      map[string]string{"code": row.BrandCode, "name": row.BrandName},
		"model":      map[string]string{"code": row.ModelCode, "name": row.ModelName},

		"price":      row.Price,
		"min_price":  row.MinPrice,
		"vin":        row.Vin,
		"name":       row.Name,
		"equipment":  "",

		"status":     vf.Status,
		"body":       vf.Body,
		"engine":     vf.Engine,
		"transmission": vf.Transmission,
		"drive":      vf.Drive,

		"images":     vf.Images,
		"_images":    vf.Images,
		"_tags":      vf.Tags,
		"_general":   vf.General,
		"image":      vf.Image,

		"link":       vf.Link,
		"dealership": vf.Dealership,
		"discount":   row.Discount,
	}

	// Parse raw autocrm JSON for detailed fields
	var raw autocrm.VehicleRaw
	if row.Raw != "" {
		if err := json.Unmarshal([]byte(row.Raw), &raw); err == nil {
			// Structured general info
			general := make([]map[string]string, 0, len(raw.General))
			for _, g := range raw.General {
				general = append(general, map[string]string{
					"name": g.Name, "value": fmt.Sprintf("%v", g.Value),
				})
			}
			resp["general"] = general

			// Specifications
			specs := make([]map[string]string, 0, len(raw.Specifications))
			for _, s := range raw.Specifications {
				specs = append(specs, map[string]string{
					"name": s.Name, "value": fmt.Sprintf("%v", s.Value),
				})
			}
			resp["specifications"] = specs

			// Split specs into 2 groups for 2-column layout
			specGroups := make([][]map[string]string, 0, 2)
			if len(specs) > 0 {
				half := (len(specs) + 1) / 2
				specGroups = append(specGroups, specs[:half])
				if half < len(specs) {
					specGroups = append(specGroups, specs[half:])
				}
			}
			resp["_specifications"] = specGroups

			// Options (filter empty strings)
			options := make([]map[string]interface{}, 0)
			nonEmptyOpts := make([]string, 0, len(raw.Options))
			for _, o := range raw.Options {
				if o != "" {
					nonEmptyOpts = append(nonEmptyOpts, o)
				}
			}
			if len(nonEmptyOpts) > 0 {
				options = append(options, map[string]interface{}{
					"group": "Комплектация", "options": nonEmptyOpts,
				})
			}
			resp["options"] = options

			// Discounts (derive from price difference)
			discounts := make([]map[string]interface{}, 0)
			if row.Price > row.MinPrice {
				discounts = append(discounts, map[string]interface{}{
					"name": "Скидка", "description": "Специальное предложение",
					"sum": row.Price - row.MinPrice, "active": true,
				})
			}
			resp["discounts"] = discounts

			// Additional info
			additional := make([]string, 0)
			if raw.ModificationName != "" {
				additional = append(additional, raw.ModificationName)
			}
			if raw.EquipmentName != "" {
				additional = append(additional, raw.EquipmentName)
			}
			if raw.GenerationName != "" {
				additional = append(additional, raw.GenerationName)
			}
			resp["_additional"] = additional

			// Updated date
			updated := raw.VehicleReceiptDate
			if updated == "" {
				updated = raw.VehicleEntryDate
			}
			if len(updated) >= 10 {
				updated = updated[:10]
				parts := strings.Split(updated, "-")
				if len(parts) == 3 {
					resp["_updated"] = parts[2] + "." + parts[1] + "." + parts[0]
				}
			}
		}
	}

	// Query recommended (same brand, random 4)
	recFilter := VehicleFilter{
		TypeID: typeID,
		Brand:  []string{row.BrandCode},
		Limit:  4,
		Sort:   "random",
	}
	recQuery, recArgs, _ := s.BuildVehicleQuery(recFilter)
	var recRows []VehicleRow
	s.db.Select(&recRows, recQuery, recArgs...)
	recItems := make([]VehicleFull, 0, len(recRows))
	if len(recRows) > 0 {
		recExtIDs := make([]string, len(recRows))
		for i, r := range recRows {
			recExtIDs[i] = strconv.Itoa(r.ExtID)
		}
		recImages := s.queryImages(recExtIDs)
		for _, r := range recRows {
			rimgs := recImages[r.ExtID]
			if rimgs == nil {
				rimgs = []ImageResp{}
			}
			item := s.rowToVehicleFull(&r, typeID, rimgs)
		item.Images = normalizeImages(item.Images)
		recItems = append(recItems, item)
		}
	}
	resp["recomended"] = recItems

	// Query others (different type, random 4)
	otherTypeID := 2
	if typeID == 2 {
		otherTypeID = 1
	}
	othFilter := VehicleFilter{
		TypeID: otherTypeID,
		Limit:  4,
		Sort:   "random",
	}
	othQuery, othArgs, _ := s.BuildVehicleQuery(othFilter)
	var othRows []VehicleRow
	s.db.Select(&othRows, othQuery, othArgs...)
	othItems := make([]VehicleFull, 0, len(othRows))
	if len(othRows) > 0 {
		othExtIDs := make([]string, len(othRows))
		for i, r := range othRows {
			othExtIDs[i] = strconv.Itoa(r.ExtID)
		}
		othImages := s.queryImages(othExtIDs)
		for _, r := range othRows {
			oimgs := othImages[r.ExtID]
			if oimgs == nil {
				oimgs = []ImageResp{}
			}
			item := s.rowToVehicleFull(&r, otherTypeID, oimgs)
		item.Images = normalizeImages(item.Images)
		othItems = append(othItems, item)
		}
	}
	resp["others"] = othItems

	// Build vehicle meta
	meta := s.buildVehicleMeta(r, typeID, &row.VehicleRow, row.Raw, imgs)
	resp["meta"] = meta

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type filterBrandRow struct {
	Code     string  `db:"code" json:"code"`
	Name     string  `db:"name" json:"name"`
	RuName   string  `db:"ru_name" json:"ru_name"`
	Vehicles int     `db:"vehicles" json:"vehicles"`
	Min      float64 `db:"min" json:"min"`
	Max      float64 `db:"max" json:"max"`
}

type filterItemRow struct {
	Code  string `db:"code" json:"code"`
	Name  string `db:"name" json:"name"`
	Count int    `db:"cnt" json:"count"`
}

type filterColorRow struct {
	Code  string `db:"code" json:"code"`
	Name  string `db:"name" json:"name"`
	Param string `db:"param" json:"param"`
	Count int    `db:"cnt" json:"count"`
}

type filterYearRow struct {
	Name  string `db:"name" json:"name"`
	Count int    `db:"cnt" json:"count"`
}

type filterModelBrandRow struct {
	Code      string `db:"code" json:"code"`
	Name      string `db:"name" json:"name"`
	BrandCode string `db:"brand_code" json:"-"`
	BrandName string `db:"brand_name" json:"-"`
	Vehicles  int    `db:"vehicles" json:"vehicles"`
}

func (s *Service) handleFilter(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	typeID := 0
	switch q.Get("type") {
	case "new", "1":
		typeID = 1
	case "used", "2":
		typeID = 2
	}

	filter := parseFilter(r)
	filter.TypeID = typeID

	brandsParam := splitQuery(q.Get("brand"))
	modelsParam := splitQuery(q.Get("model"))
	priceFrom := parseFloatQuery(q.Get("price_from"))
	priceTo := parseFloatQuery(q.Get("price_to"))

	// Brand alias expansion (e.g. chery → chery, tenet), new cars only
	var activeAlias *BrandAlias
	metaBrandCode := ""
	if typeID == 1 && len(brandsParam) == 1 && len(modelsParam) == 0 {
		a := defaultBrandAlias(brandsParam[0])
		if len(a.Codes) > 1 {
			activeAlias = &a
			metaBrandCode = brandsParam[0]
			brandsParam = a.Codes
		}
	}

	table := s.apiTable()

	joins := "JOIN yapps_app_cis_brands b ON b.id = v.brand_id"
	joins += "\nLEFT JOIN yapps_app_cis_models_new mn ON mn.id = v.model_id AND v.type_id = 1"
	joins += "\nLEFT JOIN yapps_app_cis_models_used mu ON mu.id = v.model_id AND v.type_id = 2"

	var wheres []string
	var args []interface{}
	if typeID > 0 {
		wheres = append(wheres, "v.type_id = ?")
		args = append(args, typeID)
	}
	if len(brandsParam) > 0 {
		phs := make([]string, len(brandsParam))
		for i, b := range brandsParam {
			phs[i] = "?"
			args = append(args, b)
		}
		wheres = append(wheres, fmt.Sprintf("b.code IN (%s)", strings.Join(phs, ",")))
	}
	if len(modelsParam) > 0 {
		phs := make([]string, len(modelsParam))
		for i, m := range modelsParam {
			phs[i] = "?"
			args = append(args, m)
		}
		wheres = append(wheres, fmt.Sprintf("COALESCE(mn.code, mu.code) IN (%s)", strings.Join(phs, ",")))
	}
	wheresNoPrice := append([]string{}, wheres...)
	argsNoPrice := append([]interface{}{}, args...)

	if priceFrom > 0 {
		wheres = append(wheres, "v.price >= ?")
		args = append(args, priceFrom)
	}
	if priceTo > 0 {
		wheres = append(wheres, "v.price <= ?")
		args = append(args, priceTo)
	}

	where := ""
	if len(wheres) > 0 {
		where = "WHERE " + strings.Join(wheres, " AND ")
	}
	whereNoPrice := ""
	if len(wheresNoPrice) > 0 {
		whereNoPrice = "WHERE " + strings.Join(wheresNoPrice, " AND ")
	}

	baseFrom := fmt.Sprintf("%s v\n%s", table, joins)

	var brands []filterBrandRow
	if err := s.db.Select(&brands, fmt.Sprintf(`
		SELECT b.code, b.name, COALESCE(b.ru_name,'') AS ru_name,
			COUNT(*) AS vehicles,
			COALESCE(MIN(v.price),0) AS min,
			COALESCE(MAX(v.price),0) AS max
		FROM %s
		%s
		GROUP BY b.id
		ORDER BY name
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter brands error: %v", err)
	}
	brandsOut := make([]map[string]interface{}, 0, len(brands))
	if activeAlias != nil {
		var mergedVeh int
		var mergedMin, mergedMax float64
		for _, b := range brands {
			mergedVeh += b.Vehicles
			if mergedMin == 0 || b.Min < mergedMin {
				mergedMin = b.Min
			}
			if b.Max > mergedMax {
				mergedMax = b.Max
			}
		}
		path := "/cars/new/" + brandsParam[0]
		if typeID == 2 {
			path = "/cars/used/" + brandsParam[0]
		}
		brandsOut = append(brandsOut, map[string]interface{}{
			"code": brandsParam[0], "name": activeAlias.DisplayName, "ru_name": activeAlias.DisplayName,
			"vehicles": mergedVeh, "min": mergedMin, "max": mergedMax, "path": path,
		})
	} else {
		for _, b := range brands {
			path := "/cars/new/" + b.Code
			if typeID == 2 {
				path = "/cars/used/" + b.Code
			}
			brandsOut = append(brandsOut, map[string]interface{}{
				"code": b.Code, "name": b.Name, "ru_name": b.RuName,
				"vehicles": b.Vehicles, "min": b.Min, "max": b.Max, "path": path,
			})
		}
	}

	var modelBrandRows []filterModelBrandRow
	if len(brandsParam) > 0 || len(modelsParam) > 0 {
		if err := s.db.Select(&modelBrandRows, fmt.Sprintf(`
			SELECT COALESCE(mn.code, mu.code) AS code,
				COALESCE(mn.name, mu.name) AS name,
				b.code AS brand_code,
				b.name AS brand_name,
				COUNT(*) AS vehicles
			FROM %s
			%s
			GROUP BY COALESCE(mn.code, mu.code), COALESCE(mn.name, mu.name), b.code, b.name
			ORDER BY name
		`, baseFrom, where), args...); err != nil {
			log.Printf("filter models error: %v", err)
		}
	}
	modelsOut := make([]map[string]interface{}, 0, len(modelBrandRows))
	for _, m := range modelBrandRows {
		modelsOut = append(modelsOut, map[string]interface{}{
			"code": m.Code,
			"name": m.Name,
			"vehicles": m.Vehicles,
			"brand": map[string]interface{}{
				"code": m.BrandCode,
				"name": m.BrandName,
			},
		})
	}

	var transmissions []filterItemRow
	if err := s.db.Select(&transmissions, fmt.Sprintf(`
		SELECT t.code, t.name, COUNT(*) AS cnt
		FROM %s
		JOIN yapps_app_cis_transmissions t ON t.code = v.transmission
		%s
		GROUP BY t.code ORDER BY cnt DESC
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter transmissions error: %v", err)
	}

	var engines []filterItemRow
	if err := s.db.Select(&engines, fmt.Sprintf(`
		SELECT e.code, e.name, COUNT(*) AS cnt
		FROM %s
		JOIN yapps_app_cis_engines e ON e.code = v.engine
		%s
		GROUP BY e.code ORDER BY cnt DESC
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter engines error: %v", err)
	}

	var drives []filterItemRow
	if err := s.db.Select(&drives, fmt.Sprintf(`
		SELECT d.code, d.name, COUNT(*) AS cnt
		FROM %s
		JOIN yapps_app_cis_drives d ON d.code = v.drive
		%s
		GROUP BY d.code ORDER BY cnt DESC
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter drives error: %v", err)
	}

	var bodies []filterItemRow
	if err := s.db.Select(&bodies, fmt.Sprintf(`
		SELECT bo.code, bo.name, COUNT(*) AS cnt
		FROM %s
		JOIN yapps_app_cis_bodies bo ON bo.code = v.body
		%s
		GROUP BY bo.code ORDER BY cnt DESC
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter bodies error: %v", err)
	}

	var colors []filterColorRow
	if err := s.db.Select(&colors, fmt.Sprintf(`
		SELECT c.code, c.name, COALESCE(c.param,'') AS param, COUNT(*) AS cnt
		FROM %s
		JOIN yapps_app_cis_colors c ON c.code = v.color
		%s
		GROUP BY c.code ORDER BY cnt DESC
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter colors error: %v", err)
	}

	var years []filterYearRow
	if err := s.db.Select(&years, fmt.Sprintf(`
		SELECT v.year AS name, COUNT(*) AS cnt
		FROM %s
		%s
		GROUP BY v.year ORDER BY v.year DESC
	`, baseFrom, where), args...); err != nil {
		log.Printf("filter years error: %v", err)
	}

	// Parse dealership param for filter context
	var dealershipArgs []interface{}
	dealershipWhere := ""
	if ds := q.Get("dealership"); ds != "" {
		var dsIDs []int
		for _, slug := range splitQuery(ds) {
			id, err := strconv.Atoi(slug)
			if err == nil {
				dsIDs = append(dsIDs, id)
			} else {
				var row struct {
					Code int `db:"code"`
				}
				if err := s.db.Get(&row, "SELECT code FROM yapps_app_cis_dealerships WHERE url = ?", slug); err == nil {
					dsIDs = append(dsIDs, row.Code)
				}
			}
		}
		if len(dsIDs) > 0 {
			phs := make([]string, len(dsIDs))
			for i, id := range dsIDs {
				phs[i] = "?"
				dealershipArgs = append(dealershipArgs, id)
			}
			dealershipWhere = "v.dealership_id IN (" + strings.Join(phs, ",") + ")"
		}
	}

	var dealerships []struct {
		Code      int    `db:"code" json:"code"`
		Name      string `db:"name" json:"name"`
		Url       string `db:"url" json:"url"`
		BrandCode string `db:"brand_code" json:"brand_code"`
		Vehicles  int    `db:"vehicles" json:"vehicles"`
	}
	var dealershipFrom = fmt.Sprintf(`%s v
JOIN yapps_app_cis_brands b ON b.id = v.brand_id
LEFT JOIN yapps_app_cis_models_new mn ON mn.id = v.model_id AND v.type_id = 1
LEFT JOIN yapps_app_cis_models_used mu ON mu.id = v.model_id AND v.type_id = 2
JOIN yapps_app_cis_dealerships d ON d.code = v.dealership_id`, table)
	if typeID != 2 {
		dealershipFrom += " AND d.brand_id = v.brand_id"
	}
	dealershipWheres := make([]string, len(wheresNoPrice))
	copy(dealershipWheres, wheresNoPrice)
	dealershipArgsAll := make([]interface{}, len(argsNoPrice))
	copy(dealershipArgsAll, argsNoPrice)
	if dealershipWhere != "" {
		dealershipWheres = append(dealershipWheres, dealershipWhere)
		dealershipArgsAll = append(dealershipArgsAll, dealershipArgs...)
	}
	dealershipWhereClause := ""
	if len(dealershipWheres) > 0 {
		dealershipWhereClause = "WHERE " + strings.Join(dealershipWheres, " AND ")
	}
	var dealershipQuery string
	if typeID == 2 {
		dealershipQuery = fmt.Sprintf(`
			SELECT d.code, d.name, d.url, '' AS brand_code, COUNT(*) AS vehicles
			FROM %s
			%s
			GROUP BY d.code, d.name, d.url
			ORDER BY d.name
		`, dealershipFrom, dealershipWhereClause)
	} else {
		dealershipQuery = fmt.Sprintf(`
			SELECT d.code, d.name, d.url, b.code AS brand_code, COUNT(*) AS vehicles
			FROM %s
			%s
			GROUP BY d.code, d.name, d.url, b.code
			ORDER BY d.name
		`, dealershipFrom, dealershipWhereClause)
	}
	if err := s.db.Select(&dealerships, dealershipQuery, dealershipArgsAll...); err != nil {
		log.Printf("filter dealerships error: %v", err)
	}
	dealershipsOut := make([]map[string]interface{}, 0, len(dealerships))
	for _, d := range dealerships {
		dealershipsOut = append(dealershipsOut, map[string]interface{}{
			"code":       d.Code,
			"name":       d.Name,
			"url":        d.Url,
			"brand_code": d.BrandCode,
			"vehicles":   d.Vehicles,
		})
	}

	var priceMin, priceMax float64
	if err := s.db.Get(&priceMin, fmt.Sprintf(`SELECT COALESCE(MIN(v.price),0) FROM %s %s`, baseFrom, whereNoPrice), argsNoPrice...); err != nil {
		log.Printf("filter price_min error: %v", err)
	}
	if err := s.db.Get(&priceMax, fmt.Sprintf(`SELECT COALESCE(MAX(v.price),0) FROM %s %s`, baseFrom, whereNoPrice), argsNoPrice...); err != nil {
		log.Printf("filter price_max error: %v", err)
	}

	var volumeMin, volumeMax, powerMin, powerMax, yearMin, yearMax int
	s.db.Get(&volumeMin, fmt.Sprintf(`SELECT COALESCE(MIN(v.volume),0) FROM %s %s`, baseFrom, where), args...)
	s.db.Get(&volumeMax, fmt.Sprintf(`SELECT COALESCE(MAX(v.volume),0) FROM %s %s`, baseFrom, where), args...)
	s.db.Get(&powerMin, fmt.Sprintf(`SELECT COALESCE(MIN(v.power),0) FROM %s %s`, baseFrom, where), args...)
	s.db.Get(&powerMax, fmt.Sprintf(`SELECT COALESCE(MAX(v.power),0) FROM %s %s`, baseFrom, where), args...)
	s.db.Get(&yearMin, fmt.Sprintf(`SELECT COALESCE(MIN(v.year),0) FROM %s %s`, baseFrom, where), args...)
	s.db.Get(&yearMax, fmt.Sprintf(`SELECT COALESCE(MAX(v.year),0) FROM %s %s`, baseFrom, where), args...)

	var totalCount int
	if err := s.db.Get(&totalCount, fmt.Sprintf(`SELECT COUNT(*) FROM %s %s`, baseFrom, where), args...); err != nil {
		log.Printf("filter totalCount error: %v", err)
	}

	priceMin = math.Floor(priceMin/10000) * 10000
	priceMax = math.Ceil(priceMax/10000) * 10000

	priceVal0 := priceMin
	priceVal1 := priceMax
	if priceFrom > 0 {
		priceVal0 = priceFrom
	}
	if priceTo > 0 {
		priceVal1 = priceTo
	}

	// Restore original brand code for meta level detection
	if activeAlias != nil {
		filter.Brand = []string{metaBrandCode}
	}
	meta := s.buildCatalogMeta(r, typeID, filter, totalCount)

	modeItems := []map[string]interface{}{
		{"code": "new", "name": "Новые автомобили"},
		{"code": "used", "name": "Автомобили с пробегом"},
	}

	resp := map[string]interface{}{
		"in_city":    "Краснодаре, Майкопе, Новороссийске и Яблоновском",
		"totalCount": totalCount,
		"dropLists": map[string]interface{}{
			"mode":          modeItems,
			"brands":        brandsOut,
			"models":        modelsOut,
			"transmissions": transmissions,
			"engines":       engines,
			"drives":        drives,
			"bodies":        bodies,
			"colors":        colors,
			"years":         years,
			"dealerships":   dealershipsOut,
		},
		"ranges": map[string]interface{}{
			"price":  map[string]interface{}{"min": priceMin, "max": priceMax, "value": []float64{priceVal0, priceVal1}},
			"volume": map[string]interface{}{"min": volumeMin, "max": volumeMax, "value": []int{volumeMin, volumeMax}},
			"power":  map[string]interface{}{"min": powerMin, "max": powerMax, "value": []int{powerMin, powerMax}},
			"year":   map[string]interface{}{"min": yearMin, "max": yearMax, "value": []int{yearMin, yearMax}},
		},
		"meta": meta,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Service) handleSync(w http.ResponseWriter, r *http.Request) {
	go func() {
		if err := s.FullSync(); err != nil {
			log.Printf("sync error: %v", err)
		}
	}()

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"status": "sync_started"})
}

func parseIntQuery(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func parseFloatQuery(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func splitQuery(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}


func (s *Service) getDealership(id int, brandID int) DealershipResp {
	d := DealershipResp{ID: id}
	var row struct {
		Name    string `db:"name"`
		Phone   string `db:"phone"`
		Email   string `db:"email"`
		Address string `db:"address"`
		URL     string `db:"url"`
	}
	err := s.db.Get(&row, "SELECT name, phone, email, address, url FROM yapps_app_cis_dealerships WHERE code = ? AND brand_id = ?", id, brandID)
	if err != nil {
		err = s.db.Get(&row, "SELECT name, phone, email, address, url FROM yapps_app_cis_dealerships WHERE code = ?", id)
		if err != nil {
			return d
		}
	}
	d.Name = row.Name
	d.Phone = row.Phone
	d.Email = row.Email
	d.Address = row.Address
	d.Site = row.URL
	return d
}

func (s *Service) handleRandom(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	typeID := 0
	switch q.Get("type") {
	case "1", "new":
		typeID = 1
	case "2", "used":
		typeID = 2
	}
	if typeID == 0 {
		http.Error(w, `{"error":"invalid type"}`, http.StatusBadRequest)
		return
	}

	limit := 12
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 50 {
		limit = l
	}

	// Parse filters from query, resolve special formats
	f := parseFilter(r)
	f.TypeID = typeID
	f.Sort = "random"
	f.Limit = limit

	// Parse price=min,max format
	if price := q.Get("price"); price != "" {
		parts := strings.Split(price, ",")
		if len(parts) == 2 {
			f.PriceFrom, _ = strconv.ParseFloat(parts[0], 64)
			f.PriceTo, _ = strconv.ParseFloat(parts[1], 64)
		}
	}

	// Resolve dealership slugs to numeric IDs
	if ds := q.Get("dealership"); ds != "" {
		slugs := splitQuery(ds)
		var ids []int
		for _, slug := range slugs {
			id, err := strconv.Atoi(slug)
			if err == nil {
				ids = append(ids, id)
				continue
			}
			var row struct {
				Code int `db:"code"`
			}
			if err := s.db.Get(&row, "SELECT code FROM yapps_app_cis_dealerships WHERE url = ?", slug); err == nil {
				ids = append(ids, row.Code)
			}
		}
		f.Dealership = ids
	}

	table := s.apiTable()
	where, args := s.buildConditions(f)
	args = append(args, limit)

	var rows []VehicleRow
	err := s.db.Select(&rows, fmt.Sprintf(`
		SELECT v.*,
			b.code AS brand_code,
			COALESCE(b.name,'') AS brand_name,
			COALESCE(b.ru_name,'') AS brand_ru_name,
			COALESCE(mn.code, mu.code, '') AS model_code,
			COALESCE(mn.name, mu.name, '') AS model_name,
			COALESCE(mn.ru_name, mu.ru_name, '') AS model_ru_name,
			COALESCE(mn.image, mu.image, '') AS model_image
		FROM %s v
		JOIN yapps_app_cis_brands b ON b.id = v.brand_id
		LEFT JOIN yapps_app_cis_models_new mn ON mn.id = v.model_id AND v.type_id = 1
		LEFT JOIN yapps_app_cis_models_used mu ON mu.id = v.model_id AND v.type_id = 2
		%s
		ORDER BY RAND()
		LIMIT ?
	`, table, where), args...)
	if err != nil {
		log.Printf("random vehicles error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Query images for these vehicles
	extIDs := make([]string, len(rows))
	for i, r := range rows {
		extIDs[i] = strconv.Itoa(r.ExtID)
	}
	imagesByVehicle := make(map[int][]ImageResp)
	if len(extIDs) > 0 {
		var dbImages []struct {
			ExtID   int    `db:"ext_id"`
			Detail  string `db:"detail"`
			Preview string `db:"preview"`
			Number  int    `db:"number"`
		}
		inPlaceholders := make([]string, len(extIDs))
		for i := range extIDs {
			inPlaceholders[i] = "?"
		}
		imgArgs := make([]interface{}, len(extIDs))
		for i := range extIDs {
			imgArgs[i] = extIDs[i]
		}
		s.db.Select(&dbImages, fmt.Sprintf(`
			SELECT ext_id, detail, preview, number FROM yapps_app_cis_images
			WHERE ext_id IN (%s)
			ORDER BY number ASC
		`, strings.Join(inPlaceholders, ",")), imgArgs...)
		for _, img := range dbImages {
			imagesByVehicle[img.ExtID] = append(imagesByVehicle[img.ExtID], ImageResp{
				ID:           strconv.Itoa(img.ExtID),
				Detail:       img.Detail,
				Preview:      img.Preview,
				PreviewLarge: img.Detail,
				Big:          img.Detail,
				Thumb:        img.Preview,
			})
		}
	}

	var items []VehicleFull
	for _, r := range rows {
		imgs := imagesByVehicle[r.ExtID]
		if imgs == nil {
			imgs = []ImageResp{}
		}
		item := s.rowToVehicleFull(&r, typeID, imgs)
		item.Images = normalizeImages(item.Images)
		items = append(items, item)
	}

	if items == nil {
		items = []VehicleFull{}
	}

	totalCount, _ := s.CountVehicles(f)

	var priceRange struct {
		Min float64 `db:"min" json:"min"`
		Max float64 `db:"max" json:"max"`
	}
	s.db.Get(&priceRange, fmt.Sprintf(`
		SELECT COALESCE(MIN(v.min_price),0) AS min, COALESCE(MAX(v.min_price),0) AS max
		FROM %s v`, table))

	var valueRange struct {
		Min float64 `db:"min" json:"min"`
		Max float64 `db:"max" json:"max"`
	}
	cond, condArgs := s.buildConditions(f)
	s.db.Get(&valueRange, fmt.Sprintf(`
		SELECT COALESCE(MIN(v.min_price),0) AS min, COALESCE(MAX(v.min_price),0) AS max
		FROM %s v
		JOIN yapps_app_cis_brands b ON b.id = v.brand_id
		%s`, table, cond), condArgs...)

	resp := map[string]interface{}{
		"items":       items,
		"totalCount":  totalCount,
		"ranges": map[string]interface{}{
			"price": map[string]interface{}{
				"min":   priceRange.Min,
				"max":   priceRange.Max,
				"value": valueRange,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func normalizeImages(imgs []ImageResp) []ImageResp {
	if len(imgs) >= 4 {
		return imgs[:4]
	} else if len(imgs) > 0 {
		last := imgs[len(imgs)-1]
		for len(imgs) < 4 {
			imgs = append(imgs, last)
		}
	}
	return imgs
}
