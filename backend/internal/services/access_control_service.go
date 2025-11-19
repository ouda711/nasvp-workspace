package services

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"nasvp/backend/internal/models"

	"github.com/google/uuid"
)

// AccessControlService handles smart access control for properties
type AccessControlService struct {
	DB *sql.DB
}

// NewAccessControlService creates a new access control service
func NewAccessControlService(db *sql.DB) *AccessControlService {
	return &AccessControlService{DB: db}
}

// GenerateAccessCode generates a time-limited access code for a booking
func (acs *AccessControlService) GenerateAccessCode(bookingID, propertyID, guestID string, checkIn, checkOut time.Time) (*models.AccessCode, error) {
	// Verify guest is verified
	var guestVerified bool
	err := acs.DB.QueryRow("SELECT verification_status = 'verified' FROM guests WHERE id = $1", guestID).Scan(&guestVerified)
	if err != nil {
		return nil, fmt.Errorf("failed to verify guest: %w", err)
	}
	if !guestVerified {
		return nil, fmt.Errorf("guest must be verified before receiving access code")
	}

	// Generate secure random access code
	codeBytes := make([]byte, 8)
	if _, err := rand.Read(codeBytes); err != nil {
		return nil, fmt.Errorf("failed to generate access code: %w", err)
	}
	code := hex.EncodeToString(codeBytes)

	// Set expiration to check-out date + 1 hour buffer
	expiresAt := checkOut.Add(1 * time.Hour)

	// Create access code record
	accessCode := &models.AccessCode{
		ID:         uuid.New().String(),
		BookingID:  bookingID,
		PropertyID: propertyID,
		GuestID:    guestID,
		Code:       code,
		ExpiresAt:  expiresAt,
		IsUsed:     false,
		UsageCount: 0,
		MaxUses:    50, // Allow multiple entries/exits
		CreatedAt:  time.Now(),
	}

	query := `INSERT INTO access_codes 
		(id, booking_id, property_id, guest_id, code, expires_at, is_used, usage_count, max_uses, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	
	_, err = acs.DB.Exec(query,
		accessCode.ID, accessCode.BookingID, accessCode.PropertyID, accessCode.GuestID,
		accessCode.Code, accessCode.ExpiresAt, accessCode.IsUsed, accessCode.UsageCount,
		accessCode.MaxUses, accessCode.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create access code: %w", err)
	}

	// Update booking with access code
	updateQuery := `UPDATE bookings SET access_code = $1, access_code_expires_at = $2, updated_at = $3 WHERE id = $4`
	_, err = acs.DB.Exec(updateQuery, code, expiresAt, time.Now(), bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to update booking: %w", err)
	}

	return accessCode, nil
}

// ValidateAccessCode validates an access code and logs the access
func (acs *AccessControlService) ValidateAccessCode(code, propertyID string, action string, deviceInfo map[string]interface{}) error {
	// Check if code exists and is valid
	var accessCode models.AccessCode
	query := `SELECT id, booking_id, property_id, guest_id, code, expires_at, is_used, usage_count, max_uses
	          FROM access_codes WHERE code = $1 AND property_id = $2`
	
	err := acs.DB.QueryRow(query, code, propertyID).Scan(
		&accessCode.ID, &accessCode.BookingID, &accessCode.PropertyID, &accessCode.GuestID,
		&accessCode.Code, &accessCode.ExpiresAt, &accessCode.IsUsed, &accessCode.UsageCount,
		&accessCode.MaxUses,
	)
	if err != nil {
		return fmt.Errorf("invalid access code")
	}

	// Check if code has expired
	if time.Now().After(accessCode.ExpiresAt) {
		return fmt.Errorf("access code has expired")
	}

	// Check if max uses exceeded
	if accessCode.UsageCount >= accessCode.MaxUses {
		return fmt.Errorf("access code usage limit exceeded")
	}

	// Log access
	deviceInfoJSON, _ := json.Marshal(deviceInfo)
	accessLog := models.AccessLog{
		ID:         uuid.New().String(),
		PropertyID: propertyID,
		GuestID:    accessCode.GuestID,
		BookingID:  accessCode.BookingID,
		AccessCode: code,
		Action:     action,
		DeviceInfo: models.JSONB(deviceInfo),
		Timestamp:  time.Now(),
	}

	logQuery := `INSERT INTO access_logs 
		(id, property_id, guest_id, booking_id, access_code, action, device_info, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err = acs.DB.Exec(logQuery,
		accessLog.ID, accessLog.PropertyID, accessLog.GuestID, accessLog.BookingID,
		accessLog.AccessCode, accessLog.Action, string(deviceInfoJSON), accessLog.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to log access: %w", err)
	}

	// Update usage count
	updateQuery := `UPDATE access_codes SET usage_count = usage_count + 1, updated_at = $1 WHERE id = $2`
	_, err = acs.DB.Exec(updateQuery, time.Now(), accessCode.ID)
	if err != nil {
		return fmt.Errorf("failed to update access code usage: %w", err)
	}

	return nil
}

// GetAccessHistory retrieves access history for a property
func (acs *AccessControlService) GetAccessHistory(propertyID string, limit int) ([]models.AccessLog, error) {
	query := `SELECT id, property_id, guest_id, booking_id, access_code, action, device_info, timestamp
	          FROM access_logs 
	          WHERE property_id = $1 
	          ORDER BY timestamp DESC 
	          LIMIT $2`
	
	rows, err := acs.DB.Query(query, propertyID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch access history: %w", err)
	}
	defer rows.Close()

	var logs []models.AccessLog
	for rows.Next() {
		var log models.AccessLog
		var deviceInfoJSON []byte
		err := rows.Scan(
			&log.ID, &log.PropertyID, &log.GuestID, &log.BookingID,
			&log.AccessCode, &log.Action, &deviceInfoJSON, &log.Timestamp,
		)
		if err != nil {
			continue
		}
		if len(deviceInfoJSON) > 0 {
			json.Unmarshal(deviceInfoJSON, &log.DeviceInfo)
		}
		logs = append(logs, log)
	}

	return logs, nil
}

