package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"nasvp/backend/internal/models"
	"nasvp/backend/internal/services"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

// Handler struct holds dependencies
type Handler struct {
	DB                  *sql.DB
	VerificationSvc     *services.VerificationService
	AccessControlSvc    *services.AccessControlService
	EmergencySvc        *services.EmergencyService
	SafetyScoreSvc      *services.SafetyScoreService
}

// NewHandler creates a new handler instance
func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		DB:               db,
		VerificationSvc:  services.NewVerificationService(db),
		AccessControlSvc: services.NewAccessControlService(db),
		EmergencySvc:     services.NewEmergencyService(db),
		SafetyScoreSvc:   services.NewSafetyScoreService(db),
	}
}

// HealthCheck returns API health status
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status":  "healthy",
		"service": "NASVP Backend API",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CreatePropertyOwner handles property owner registration
func (h *Handler) CreatePropertyOwner(w http.ResponseWriter, r *http.Request) {
	var owner models.PropertyOwner
	if err := json.NewDecoder(r.Body).Decode(&owner); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if owner.NationalID == "" && owner.PassportNumber == "" {
		http.Error(w, "National ID or Passport Number is required", http.StatusBadRequest)
		return
	}
	if owner.KRAPIN == "" || owner.FullName == "" || owner.Email == "" || owner.PhoneNumber == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	owner.ID = uuid.New().String()
	owner.VerificationStatus = "pending"
	owner.CreatedAt = time.Now()
	owner.UpdatedAt = time.Now()

	query := `INSERT INTO property_owners 
		(id, national_id, passport_number, kra_pin, full_name, email, phone_number, 
		 police_clearance_id, verification_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	
	_, err := h.DB.Exec(query,
		owner.ID, owner.NationalID, owner.PassportNumber, owner.KRAPIN,
		owner.FullName, owner.Email, owner.PhoneNumber, owner.PoliceClearanceID,
		owner.VerificationStatus, owner.CreatedAt, owner.UpdatedAt,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create property owner: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(owner)
}

// GetPropertyOwner retrieves a property owner by ID
func (h *Handler) GetPropertyOwner(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var owner models.PropertyOwner
	query := `SELECT id, national_id, passport_number, kra_pin, full_name, email, phone_number,
	          police_clearance_id, verification_status, created_at, updated_at
	          FROM property_owners WHERE id = $1`
	
	err := h.DB.QueryRow(query, id).Scan(
		&owner.ID, &owner.NationalID, &owner.PassportNumber, &owner.KRAPIN,
		&owner.FullName, &owner.Email, &owner.PhoneNumber, &owner.PoliceClearanceID,
		&owner.VerificationStatus, &owner.CreatedAt, &owner.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		http.Error(w, "Property owner not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch property owner: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(owner)
}

// VerifyPropertyOwner handles property owner verification
func (h *Handler) VerifyPropertyOwner(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	err := h.VerificationSvc.VerifyPropertyOwner(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Verification failed: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Property owner verified successfully",
		"status":  "verified",
	})
}

// VerifyGuest handles guest identity verification (KYC)
func (h *Handler) VerifyGuest(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form for file uploads
	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	guestID := r.FormValue("guest_id")
	if guestID == "" {
		http.Error(w, "guest_id is required", http.StatusBadRequest)
		return
	}

	// Get ID image
	idFile, _, err := r.FormFile("id_image")
	if err != nil {
		http.Error(w, "id_image is required", http.StatusBadRequest)
		return
	}
	defer idFile.Close()
	idImageData, err := io.ReadAll(idFile)
	if err != nil {
		http.Error(w, "Failed to read ID image", http.StatusBadRequest)
		return
	}

	// Get selfie image
	selfieFile, _, err := r.FormFile("selfie_image")
	if err != nil {
		http.Error(w, "selfie_image is required", http.StatusBadRequest)
		return
	}
	defer selfieFile.Close()
	selfieImageData, err := io.ReadAll(selfieFile)
	if err != nil {
		http.Error(w, "Failed to read selfie image", http.StatusBadRequest)
		return
	}

	err = h.VerificationSvc.VerifyGuest(guestID, idImageData, selfieImageData)
	if err != nil {
		http.Error(w, fmt.Sprintf("Verification failed: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Guest verified successfully",
		"status":  "verified",
	})
}

// GetGuest retrieves a guest by ID
func (h *Handler) GetGuest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var guest models.Guest
	var idOCRDataJSON []byte
	query := `SELECT id, national_id, passport_number, full_name, email, phone_number,
	          verification_status, facial_verified, id_ocr_data, created_at, updated_at
	          FROM guests WHERE id = $1`
	
	err := h.DB.QueryRow(query, id).Scan(
		&guest.ID, &guest.NationalID, &guest.PassportNumber, &guest.FullName,
		&guest.Email, &guest.PhoneNumber, &guest.VerificationStatus, &guest.FacialVerified,
		&idOCRDataJSON, &guest.CreatedAt, &guest.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		http.Error(w, "Guest not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch guest: %v", err), http.StatusInternalServerError)
		return
	}

	if len(idOCRDataJSON) > 0 {
		json.Unmarshal(idOCRDataJSON, &guest.IDOCRData)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(guest)
}

// CreateProperty handles property/unit registration
func (h *Handler) CreateProperty(w http.ResponseWriter, r *http.Request) {
	var property models.Property
	if err := json.NewDecoder(r.Body).Decode(&property); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if property.OwnerID == "" || property.UnitNumber == "" || property.Address == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Verify owner exists and is verified
	var ownerVerified bool
	err := h.DB.QueryRow(
		"SELECT verification_status = 'verified' FROM property_owners WHERE id = $1",
		property.OwnerID,
	).Scan(&ownerVerified)
	if err == sql.ErrNoRows {
		http.Error(w, "Property owner not found", http.StatusNotFound)
		return
	}
	if !ownerVerified {
		http.Error(w, "Property owner must be verified before registering property", http.StatusBadRequest)
		return
	}

	property.ID = uuid.New().String()
	property.RegistrationStatus = "pending"
	property.SafetyScore = 0.0
	property.CreatedAt = time.Now()
	property.UpdatedAt = time.Now()

	// Convert JSONB fields
	emergencyExitsJSON, _ := json.Marshal(property.EmergencyExits)
	unitLayoutJSON, _ := json.Marshal(property.UnitLayout)

	query := `INSERT INTO properties 
		(id, owner_id, building_id, building_name, unit_number, address, city, county,
		 emergency_exits, unit_layout, has_iot_sensors, safety_score, registration_status,
		 lease_agreement_url, strata_approval_url, smart_lock_device_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`
	
	_, err = h.DB.Exec(query,
		property.ID, property.OwnerID, property.BuildingID, property.BuildingName,
		property.UnitNumber, property.Address, property.City, property.County,
		string(emergencyExitsJSON), string(unitLayoutJSON),
		property.HasIotSensors, property.SafetyScore, property.RegistrationStatus,
		property.LeaseAgreementURL, property.StrataApprovalURL, property.SmartLockDeviceID,
		property.CreatedAt, property.UpdatedAt,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create property: %v", err), http.StatusInternalServerError)
		return
	}

	// Calculate initial safety score
	go h.SafetyScoreSvc.CalculateSafetyScore(property.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(property)
}

// GetProperty retrieves a property by ID
func (h *Handler) GetProperty(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var property models.Property
	var buildingID sql.NullString
	var emergencyExitsJSON, unitLayoutJSON []byte

	query := `SELECT id, owner_id, building_id, building_name, unit_number, address, city, county,
	          emergency_exits, unit_layout, has_iot_sensors, safety_score, registration_status,
	          lease_agreement_url, strata_approval_url, smart_lock_device_id, created_at, updated_at
	          FROM properties WHERE id = $1`
	
	err := h.DB.QueryRow(query, id).Scan(
		&property.ID, &property.OwnerID, &buildingID, &property.BuildingName,
		&property.UnitNumber, &property.Address, &property.City, &property.County,
		&emergencyExitsJSON, &unitLayoutJSON,
		&property.HasIotSensors, &property.SafetyScore, &property.RegistrationStatus,
		&property.LeaseAgreementURL, &property.StrataApprovalURL, &property.SmartLockDeviceID,
		&property.CreatedAt, &property.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		http.Error(w, "Property not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch property: %v", err), http.StatusInternalServerError)
		return
	}

	if buildingID.Valid {
		property.BuildingID = buildingID.String
	}
	if len(emergencyExitsJSON) > 0 {
		json.Unmarshal(emergencyExitsJSON, &property.EmergencyExits)
	}
	if len(unitLayoutJSON) > 0 {
		json.Unmarshal(unitLayoutJSON, &property.UnitLayout)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(property)
}

// ListProperties lists all properties with optional filters
func (h *Handler) ListProperties(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	county := r.URL.Query().Get("county")
	status := r.URL.Query().Get("status")

	query := `SELECT id, owner_id, building_id, building_name, unit_number, address, city, county,
	          emergency_exits, unit_layout, has_iot_sensors, safety_score, registration_status,
	          lease_agreement_url, strata_approval_url, smart_lock_device_id, created_at, updated_at
	          FROM properties WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if city != "" {
		query += fmt.Sprintf(" AND city = $%d", argPos)
		args = append(args, city)
		argPos++
	}
	if county != "" {
		query += fmt.Sprintf(" AND county = $%d", argPos)
		args = append(args, county)
		argPos++
	}
	if status != "" {
		query += fmt.Sprintf(" AND registration_status = $%d", argPos)
		args = append(args, status)
		argPos++
	}

	query += " ORDER BY created_at DESC"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch properties: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var properties []models.Property
	for rows.Next() {
		var property models.Property
		var buildingID sql.NullString
		var emergencyExitsJSON, unitLayoutJSON []byte

		err := rows.Scan(
			&property.ID, &property.OwnerID, &buildingID, &property.BuildingName,
			&property.UnitNumber, &property.Address, &property.City, &property.County,
			&emergencyExitsJSON, &unitLayoutJSON,
			&property.HasIotSensors, &property.SafetyScore, &property.RegistrationStatus,
			&property.LeaseAgreementURL, &property.StrataApprovalURL, &property.SmartLockDeviceID,
			&property.CreatedAt, &property.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if buildingID.Valid {
			property.BuildingID = buildingID.String
		}
		if len(emergencyExitsJSON) > 0 {
			json.Unmarshal(emergencyExitsJSON, &property.EmergencyExits)
		}
		if len(unitLayoutJSON) > 0 {
			json.Unmarshal(unitLayoutJSON, &property.UnitLayout)
		}

		properties = append(properties, property)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(properties)
}

// GenerateAccessCode generates a time-limited access code for guests
func (h *Handler) GenerateAccessCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookingID  string    `json:"booking_id"`
		PropertyID string    `json:"property_id"`
		GuestID    string    `json:"guest_id"`
		CheckIn    time.Time `json:"check_in"`
		CheckOut   time.Time `json:"check_out"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	accessCode, err := h.AccessControlSvc.GenerateAccessCode(
		req.BookingID, req.PropertyID, req.GuestID, req.CheckIn, req.CheckOut,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate access code: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(accessCode)
}

// LogAccess logs entry/exit events
func (h *Handler) LogAccess(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code       string                 `json:"code"`
		PropertyID string                 `json:"property_id"`
		Action     string                 `json:"action"`
		DeviceInfo map[string]interface{} `json:"device_info"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Action != "entry" && req.Action != "exit" {
		http.Error(w, "Action must be 'entry' or 'exit'", http.StatusBadRequest)
		return
	}

	err := h.AccessControlSvc.ValidateAccessCode(req.Code, req.PropertyID, req.Action, req.DeviceInfo)
	if err != nil {
		http.Error(w, fmt.Sprintf("Access denied: %v", err), http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Access logged successfully",
		"action":  req.Action,
	})
}

// GetAccessHistory retrieves access history for a property
func (h *Handler) GetAccessHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	propertyID := vars["propertyId"]

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		fmt.Sscanf(limitStr, "%d", &limit)
	}

	logs, err := h.AccessControlSvc.GetAccessHistory(propertyID, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch access history: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// HandlePanicButton handles panic button emergency alerts
func (h *Handler) HandlePanicButton(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PropertyID  string                 `json:"property_id"`
		GuestID     string                 `json:"guest_id,omitempty"`
		BookingID   string                 `json:"booking_id,omitempty"`
		LocationData map[string]interface{} `json:"location_data,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.PropertyID == "" {
		http.Error(w, "property_id is required", http.StatusBadRequest)
		return
	}

	alert, err := h.EmergencySvc.HandlePanicButton(
		req.PropertyID, req.GuestID, req.BookingID, req.LocationData,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to handle panic button: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(alert)
}

// GetAlerts retrieves emergency alerts
func (h *Handler) GetAlerts(w http.ResponseWriter, r *http.Request) {
	propertyID := r.URL.Query().Get("property_id")
	status := r.URL.Query().Get("status")
	limit := 50
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		fmt.Sscanf(limitStr, "%d", &limit)
	}

	alerts, err := h.EmergencySvc.GetAlerts(propertyID, status, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch alerts: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alerts)
}

// CreateGuest handles guest registration
func (h *Handler) CreateGuest(w http.ResponseWriter, r *http.Request) {
	var guest models.Guest
	if err := json.NewDecoder(r.Body).Decode(&guest); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if guest.NationalID == "" && guest.PassportNumber == "" {
		http.Error(w, "National ID or Passport Number is required", http.StatusBadRequest)
		return
	}
	if guest.FullName == "" || guest.Email == "" || guest.PhoneNumber == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	guest.ID = uuid.New().String()
	guest.VerificationStatus = "pending"
	guest.FacialVerified = false
	guest.CreatedAt = time.Now()
	guest.UpdatedAt = time.Now()

	query := `INSERT INTO guests 
		(id, national_id, passport_number, full_name, email, phone_number,
		 verification_status, facial_verified, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	
	_, err := h.DB.Exec(query,
		guest.ID, guest.NationalID, guest.PassportNumber, guest.FullName,
		guest.Email, guest.PhoneNumber, guest.VerificationStatus, guest.FacialVerified,
		guest.CreatedAt, guest.UpdatedAt,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create guest: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(guest)
}

// CreateBooking handles booking creation
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var booking models.Booking
	if err := json.NewDecoder(r.Body).Decode(&booking); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if booking.PropertyID == "" || booking.GuestID == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Verify guest is verified
	var guestVerified bool
	err := h.DB.QueryRow(
		"SELECT verification_status = 'verified' FROM guests WHERE id = $1",
		booking.GuestID,
	).Scan(&guestVerified)
	if err == sql.ErrNoRows {
		http.Error(w, "Guest not found", http.StatusNotFound)
		return
	}
	if !guestVerified {
		http.Error(w, "Guest must be verified before booking", http.StatusBadRequest)
		return
	}

	booking.ID = uuid.New().String()
	booking.BookingStatus = "pending"
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	query := `INSERT INTO bookings 
		(id, property_id, guest_id, check_in_date, check_out_date, booking_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err = h.DB.Exec(query,
		booking.ID, booking.PropertyID, booking.GuestID,
		booking.CheckInDate, booking.CheckOutDate, booking.BookingStatus,
		booking.CreatedAt, booking.UpdatedAt,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create booking: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(booking)
}

// CreateBuilding handles building registration
func (h *Handler) CreateBuilding(w http.ResponseWriter, r *http.Request) {
	var building models.Building
	if err := json.NewDecoder(r.Body).Decode(&building); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if building.Name == "" || building.Address == "" || building.City == "" || building.County == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	building.ID = uuid.New().String()
	building.ComplianceStatus = "pending"
	building.CreatedAt = time.Now()
	building.UpdatedAt = time.Now()

	query := `INSERT INTO buildings 
		(id, name, address, city, county, manager_name, manager_contact, compliance_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	
	_, err := h.DB.Exec(query,
		building.ID, building.Name, building.Address, building.City, building.County,
		building.ManagerName, building.ManagerContact, building.ComplianceStatus,
		building.CreatedAt, building.UpdatedAt,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create building: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(building)
}

// GetBuildingProperties retrieves all properties in a building
func (h *Handler) GetBuildingProperties(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	buildingID := vars["buildingId"]

	query := `SELECT id, owner_id, building_id, building_name, unit_number, address, city, county,
	          emergency_exits, unit_layout, has_iot_sensors, safety_score, registration_status,
	          lease_agreement_url, strata_approval_url, smart_lock_device_id, created_at, updated_at
	          FROM properties WHERE building_id = $1 ORDER BY unit_number`
	
	rows, err := h.DB.Query(query, buildingID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch properties: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var properties []models.Property
	for rows.Next() {
		var property models.Property
		var buildingID sql.NullString
		var emergencyExitsJSON, unitLayoutJSON []byte

		err := rows.Scan(
			&property.ID, &property.OwnerID, &buildingID, &property.BuildingName,
			&property.UnitNumber, &property.Address, &property.City, &property.County,
			&emergencyExitsJSON, &unitLayoutJSON,
			&property.HasIotSensors, &property.SafetyScore, &property.RegistrationStatus,
			&property.LeaseAgreementURL, &property.StrataApprovalURL, &property.SmartLockDeviceID,
			&property.CreatedAt, &property.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if buildingID.Valid {
			property.BuildingID = buildingID.String
		}
		if len(emergencyExitsJSON) > 0 {
			json.Unmarshal(emergencyExitsJSON, &property.EmergencyExits)
		}
		if len(unitLayoutJSON) > 0 {
			json.Unmarshal(unitLayoutJSON, &property.UnitLayout)
		}

		properties = append(properties, property)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(properties)
}

// CreateSafetyRating handles safety rating submission
func (h *Handler) CreateSafetyRating(w http.ResponseWriter, r *http.Request) {
	var rating models.SafetyRating
	if err := json.NewDecoder(r.Body).Decode(&rating); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate rating
	if rating.Rating < 1 || rating.Rating > 5 {
		http.Error(w, "Rating must be between 1 and 5", http.StatusBadRequest)
		return
	}

	rating.ID = uuid.New().String()
	rating.CreatedAt = time.Now()

	query := `INSERT INTO safety_ratings 
		(id, property_id, guest_id, host_id, rating, comments, incident_type, is_anonymous, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	
	_, err := h.DB.Exec(query,
		rating.ID, rating.PropertyID, rating.GuestID, rating.HostID,
		rating.Rating, rating.Comments, rating.IncidentType, rating.IsAnonymous,
		rating.CreatedAt,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create safety rating: %v", err), http.StatusInternalServerError)
		return
	}

	// Recalculate safety score for the property
	if rating.PropertyID != "" {
		go h.SafetyScoreSvc.CalculateSafetyScore(rating.PropertyID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(rating)
}

// GetPropertySafetyScore retrieves safety score for a property
func (h *Handler) GetPropertySafetyScore(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	propertyID := vars["id"]

	score, err := h.SafetyScoreSvc.CalculateSafetyScore(propertyID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to calculate safety score: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"property_id": propertyID,
		"safety_score": score,
	})
}

// GetBuildingCompliance retrieves compliance records for a building
func (h *Handler) GetBuildingCompliance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	buildingID := vars["buildingId"]

	query := `SELECT id, building_id, property_id, compliance_type, status, notes,
	          reviewed_by, reviewed_at, created_at, updated_at
	          FROM building_compliance WHERE building_id = $1 ORDER BY created_at DESC`
	
	rows, err := h.DB.Query(query, buildingID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch compliance records: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var complianceRecords []models.BuildingCompliance
	for rows.Next() {
		var record models.BuildingCompliance
		var reviewedAt sql.NullTime

		err := rows.Scan(
			&record.ID, &record.BuildingID, &record.PropertyID, &record.ComplianceType,
			&record.Status, &record.Notes, &record.ReviewedBy, &reviewedAt,
			&record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if reviewedAt.Valid {
			record.ReviewedAt = &reviewedAt.Time
		}

		complianceRecords = append(complianceRecords, record)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(complianceRecords)
}
