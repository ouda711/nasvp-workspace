package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSONB is a helper type for PostgreSQL JSONB fields
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// PropertyOwner represents a property owner in the system
type PropertyOwner struct {
	ID                  string    `json:"id"`
	NationalID          string    `json:"national_id"`
	PassportNumber      string    `json:"passport_number,omitempty"`
	KRAPIN              string    `json:"kra_pin"`
	FullName            string    `json:"full_name"`
	Email               string    `json:"email"`
	PhoneNumber         string    `json:"phone_number"`
	PoliceClearanceID   string    `json:"police_clearance_id,omitempty"`
	VerificationStatus  string    `json:"verification_status"` // pending, verified, rejected
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// Guest represents a guest/user in the system
type Guest struct {
	ID                 string    `json:"id"`
	NationalID         string    `json:"national_id"`
	PassportNumber     string    `json:"passport_number,omitempty"`
	FullName           string    `json:"full_name"`
	Email              string    `json:"email"`
	PhoneNumber        string    `json:"phone_number"`
	VerificationStatus string    `json:"verification_status"` // pending, verified, rejected
	FacialVerified     bool      `json:"facial_verified"`
	FacialBiometricData string   `json:"-"` // Not exposed in JSON for security
	IDOCRData          JSONB     `json:"id_ocr_data,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// Building represents an apartment building
type Building struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Address         string    `json:"address"`
	City            string    `json:"city"`
	County          string    `json:"county"`
	ManagerName     string    `json:"manager_name,omitempty"`
	ManagerContact  string    `json:"manager_contact,omitempty"`
	ComplianceStatus string   `json:"compliance_status"` // pending, approved, rejected
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Property represents an Airbnb unit/property
type Property struct {
	ID                 string    `json:"id"`
	OwnerID            string    `json:"owner_id"`
	BuildingID         string    `json:"building_id,omitempty"`
	BuildingName       string    `json:"building_name"`
	UnitNumber         string    `json:"unit_number"`
	Address            string    `json:"address"`
	City               string    `json:"city"`
	County             string    `json:"county"`
	EmergencyExits     JSONB     `json:"emergency_exits,omitempty"` // Array of exit locations
	UnitLayout         JSONB     `json:"unit_layout,omitempty"`     // Unit layout data
	HasIotSensors      bool      `json:"has_iot_sensors"`
	SafetyScore        float64   `json:"safety_score"`
	RegistrationStatus string    `json:"registration_status"` // pending, approved, rejected, suspended
	LeaseAgreementURL  string    `json:"lease_agreement_url,omitempty"`
	StrataApprovalURL  string    `json:"strata_approval_url,omitempty"`
	SmartLockDeviceID  string    `json:"smart_lock_device_id,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// Booking represents a guest booking
type Booking struct {
	ID                  string    `json:"id"`
	PropertyID          string    `json:"property_id"`
	GuestID             string    `json:"guest_id"`
	CheckInDate         time.Time `json:"check_in_date"`
	CheckOutDate        time.Time `json:"check_out_date"`
	BookingStatus       string    `json:"booking_status"` // pending, confirmed, active, completed, cancelled
	AccessCode          string    `json:"access_code,omitempty"`
	AccessCodeExpiresAt *time.Time `json:"access_code_expires_at,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// AccessLog represents an entry/exit log
type AccessLog struct {
	ID         string    `json:"id"`
	PropertyID string    `json:"property_id"`
	GuestID    string    `json:"guest_id,omitempty"`
	BookingID  string    `json:"booking_id,omitempty"`
	AccessCode string    `json:"access_code"`
	Action     string    `json:"action"` // entry, exit
	DeviceInfo JSONB     `json:"device_info,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

// IoTSensor represents an IoT sensor device
type IoTSensor struct {
	ID           string    `json:"id"`
	PropertyID   string    `json:"property_id"`
	SensorType   string    `json:"sensor_type"` // noise, motion, panic_button, deadbolt_alarm
	DeviceID     string    `json:"device_id"`
	IsActive     bool      `json:"is_active"`
	LastReadingAt *time.Time `json:"last_reading_at,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// IoTSensorReading represents a reading from an IoT sensor
type IoTSensorReading struct {
	ID              string    `json:"id"`
	SensorID        string    `json:"sensor_id"`
	PropertyID      string    `json:"property_id"`
	ReadingType     string    `json:"reading_type"`
	ReadingValue    float64   `json:"reading_value,omitempty"`
	Metadata        JSONB     `json:"metadata,omitempty"`
	DetectedPattern string    `json:"detected_pattern,omitempty"` // e.g., 'scream', 'fight', 'abnormal_motion'
	AlertTriggered  bool      `json:"alert_triggered"`
	Timestamp       time.Time `json:"timestamp"`
}

// EmergencyAlert represents an emergency alert/incident
type EmergencyAlert struct {
	ID                  string    `json:"id"`
	PropertyID          string    `json:"property_id"`
	GuestID             string    `json:"guest_id,omitempty"`
	BookingID           string    `json:"booking_id,omitempty"`
	SensorID            string    `json:"sensor_id,omitempty"`
	AlertType           string    `json:"alert_type"` // panic_button, noise_sensor, motion_sensor, deadbolt_alarm, manual
	Severity            string    `json:"severity"`   // low, medium, high, critical
	Status              string    `json:"status"`     // active, acknowledged, resolved, false_alarm
	LocationData        JSONB     `json:"location_data,omitempty"`
	IncidentTimeline    JSONB     `json:"incident_timeline,omitempty"` // Compiled evidence timeline
	PoliceNotified      bool      `json:"police_notified"`
	PoliceReferenceNumber string  `json:"police_reference_number,omitempty"`
	SecurityNotified    bool      `json:"security_notified"`
	ResolvedAt          *time.Time `json:"resolved_at,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// SafetyRating represents a safety rating by guest or host
type SafetyRating struct {
	ID          string    `json:"id"`
	PropertyID  string    `json:"property_id,omitempty"`
	GuestID     string    `json:"guest_id,omitempty"`
	HostID      string    `json:"host_id,omitempty"`
	Rating      int       `json:"rating"` // 1-5
	Comments    string    `json:"comments,omitempty"`
	IncidentType string   `json:"incident_type,omitempty"` // safety, cleanliness, suspicious, host_behavior, guest_behavior
	IsAnonymous bool      `json:"is_anonymous"`
	CreatedAt   time.Time `json:"created_at"`
}

// BuildingCompliance represents building-level compliance records
type BuildingCompliance struct {
	ID            string     `json:"id"`
	BuildingID    string     `json:"building_id"`
	PropertyID    string     `json:"property_id"`
	ComplianceType string    `json:"compliance_type"` // airbnb_registration, safety_audit, access_control
	Status        string     `json:"status"`          // pending, approved, rejected, suspended
	Notes         string     `json:"notes,omitempty"`
	ReviewedBy    string     `json:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// AccessCode represents a time-limited access code
type AccessCode struct {
	ID         string    `json:"id"`
	BookingID  string    `json:"booking_id"`
	PropertyID string    `json:"property_id"`
	GuestID    string    `json:"guest_id"`
	Code       string    `json:"code"`
	ExpiresAt  time.Time `json:"expires_at"`
	IsUsed     bool      `json:"is_used"`
	UsageCount int       `json:"usage_count"`
	MaxUses    int       `json:"max_uses"`
	CreatedAt  time.Time `json:"created_at"`
}

// IntegrationLog represents logs from government integrations
type IntegrationLog struct {
	ID            string    `json:"id"`
	IntegrationType string  `json:"integration_type"` // ecitizen, kra, ntsa, police, county
	EntityType    string    `json:"entity_type"`      // property_owner, guest, property, alert
	EntityID      string    `json:"entity_id"`
	RequestData   JSONB     `json:"request_data,omitempty"`
	ResponseData  JSONB     `json:"response_data,omitempty"`
	Status        string    `json:"status"`          // success, failed, pending
	ErrorMessage  string    `json:"error_message,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

