package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"nasvp/backend/internal/integrations"
	"nasvp/backend/internal/models"

	"github.com/google/uuid"
)

// EmergencyService handles emergency alerts and rapid response
type EmergencyService struct {
	DB              *sql.DB
	IntegrationSvc  *integrations.IntegrationService
}

// NewEmergencyService creates a new emergency service
func NewEmergencyService(db *sql.DB) *EmergencyService {
	return &EmergencyService{
		DB:             db,
		IntegrationSvc: integrations.NewIntegrationService(db),
	}
}

// HandlePanicButton processes a panic button emergency alert
func (es *EmergencyService) HandlePanicButton(propertyID, guestID, bookingID string, locationData map[string]interface{}) (*models.EmergencyAlert, error) {
	alert := &models.EmergencyAlert{
		ID:               uuid.New().String(),
		PropertyID:       propertyID,
		GuestID:          guestID,
		BookingID:        bookingID,
		AlertType:        "panic_button",
		Severity:         "critical",
		Status:           "active",
		LocationData:     models.JSONB(locationData),
		PoliceNotified:   false,
		SecurityNotified: false,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Get property details for location
	var property models.Property
	query := `SELECT id, address, city, county, building_name, unit_number FROM properties WHERE id = $1`
	err := es.DB.QueryRow(query, propertyID).Scan(
		&property.ID, &property.Address, &property.City, &property.County,
		&property.BuildingName, &property.UnitNumber,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch property: %w", err)
	}

	// Compile incident timeline
	timeline := es.compileIncidentTimeline(propertyID, guestID, bookingID)
	alert.IncidentTimeline = models.JSONB(timeline)

	// Save alert
	locationJSON, _ := json.Marshal(locationData)
	timelineJSON, _ := json.Marshal(timeline)
	
	insertQuery := `INSERT INTO emergency_alerts 
		(id, property_id, guest_id, booking_id, alert_type, severity, status, 
		 location_data, incident_timeline, police_notified, security_notified, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	
	_, err = es.DB.Exec(insertQuery,
		alert.ID, alert.PropertyID, alert.GuestID, alert.BookingID,
		alert.AlertType, alert.Severity, alert.Status,
		string(locationJSON), string(timelineJSON),
		alert.PoliceNotified, alert.SecurityNotified,
		alert.CreatedAt, alert.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create emergency alert: %w", err)
	}

	// Trigger rapid response
	go es.triggerRapidResponse(alert, &property)

	return alert, nil
}

// HandleSensorAlert processes an alert from an IoT sensor
func (es *EmergencyService) HandleSensorAlert(sensorID, propertyID string, readingType, detectedPattern string, severity string) (*models.EmergencyAlert, error) {
	alert := &models.EmergencyAlert{
		ID:            uuid.New().String(),
		PropertyID:    propertyID,
		SensorID:      sensorID,
		AlertType:     readingType, // e.g., "noise_sensor", "motion_sensor"
		Severity:      severity,
		Status:        "active",
		PoliceNotified: false,
		SecurityNotified: false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Get property and active booking
	var property models.Property
	var bookingID, guestID string
	
	query := `SELECT id, address, city, county, building_name, unit_number FROM properties WHERE id = $1`
	err := es.DB.QueryRow(query, propertyID).Scan(
		&property.ID, &property.Address, &property.City, &property.County,
		&property.BuildingName, &property.UnitNumber,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch property: %w", err)
	}

	// Get active booking if any
	bookingQuery := `SELECT id, guest_id FROM bookings 
	                 WHERE property_id = $1 AND booking_status = 'active' 
	                 AND check_in_date <= $2 AND check_out_date >= $2 
	                 LIMIT 1`
	err = es.DB.QueryRow(bookingQuery, propertyID, time.Now()).Scan(&bookingID, &guestID)
	if err == nil {
		alert.BookingID = bookingID
		alert.GuestID = guestID
	}

	// Compile incident timeline
	timeline := es.compileIncidentTimeline(propertyID, guestID, bookingID)
	alert.IncidentTimeline = models.JSONB(timeline)

	// Save alert
	timelineJSON, _ := json.Marshal(timeline)
	insertQuery := `INSERT INTO emergency_alerts 
		(id, property_id, guest_id, booking_id, sensor_id, alert_type, severity, status,
		 incident_timeline, police_notified, security_notified, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	
	_, err = es.DB.Exec(insertQuery,
		alert.ID, alert.PropertyID, alert.GuestID, alert.BookingID, alert.SensorID,
		alert.AlertType, alert.Severity, alert.Status,
		string(timelineJSON),
		alert.PoliceNotified, alert.SecurityNotified,
		alert.CreatedAt, alert.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create emergency alert: %w", err)
	}

	// Trigger rapid response if severity is high or critical
	if severity == "high" || severity == "critical" {
		go es.triggerRapidResponse(alert, &property)
	}

	return alert, nil
}

// compileIncidentTimeline compiles all relevant evidence for an incident
func (es *EmergencyService) compileIncidentTimeline(propertyID, guestID, bookingID string) map[string]interface{} {
	timeline := make(map[string]interface{})
	timeline["compiled_at"] = time.Now().Format(time.RFC3339)

	// Get access logs
	if bookingID != "" {
		var accessLogs []map[string]interface{}
		query := `SELECT id, action, device_info, timestamp 
		          FROM access_logs 
		          WHERE booking_id = $1 
		          ORDER BY timestamp ASC`
		rows, _ := es.DB.Query(query, bookingID)
		for rows.Next() {
			var logID, action string
			var deviceInfoJSON []byte
			var timestamp time.Time
			if err := rows.Scan(&logID, &action, &deviceInfoJSON, &timestamp); err == nil {
				var deviceInfo map[string]interface{}
				json.Unmarshal(deviceInfoJSON, &deviceInfo)
				accessLogs = append(accessLogs, map[string]interface{}{
					"id":         logID,
					"action":     action,
					"device_info": deviceInfo,
					"timestamp":  timestamp.Format(time.RFC3339),
				})
			}
		}
		rows.Close()
		timeline["access_logs"] = accessLogs
	}

	// Get guest verification data
	if guestID != "" {
		var guest models.Guest
		query := `SELECT id, national_id, full_name, email, phone_number, verification_status, id_ocr_data
		          FROM guests WHERE id = $1`
		if err := es.DB.QueryRow(query, guestID).Scan(
			&guest.ID, &guest.NationalID, &guest.FullName, &guest.Email,
			&guest.PhoneNumber, &guest.VerificationStatus, &guest.IDOCRData,
		); err == nil {
			timeline["guest_verification"] = map[string]interface{}{
				"id":                guest.ID,
				"national_id":       guest.NationalID,
				"full_name":         guest.FullName,
				"verification_status": guest.VerificationStatus,
			}
		}
	}

	// Get recent sensor readings
	var sensorReadings []map[string]interface{}
	query := `SELECT id, reading_type, detected_pattern, timestamp 
	          FROM iot_sensor_readings 
	          WHERE property_id = $1 AND timestamp >= NOW() - INTERVAL '24 hours'
	          ORDER BY timestamp DESC`
	rows, _ := es.DB.Query(query, propertyID)
	for rows.Next() {
		var id, readingType, pattern string
		var timestamp time.Time
		if err := rows.Scan(&id, &readingType, &pattern, &timestamp); err == nil {
			sensorReadings = append(sensorReadings, map[string]interface{}{
				"id":               id,
				"reading_type":     readingType,
				"detected_pattern": pattern,
				"timestamp":        timestamp.Format(time.RFC3339),
			})
		}
	}
	rows.Close()
	timeline["sensor_readings"] = sensorReadings

	return timeline
}

// triggerRapidResponse sends alerts to police and security
func (es *EmergencyService) triggerRapidResponse(alert *models.EmergencyAlert, property *models.Property) {
	// Notify police
	policeRef, err := es.IntegrationSvc.NotifyPolice(alert, property)
	if err == nil && policeRef != "" {
		es.DB.Exec("UPDATE emergency_alerts SET police_notified = true, police_reference_number = $1 WHERE id = $2",
			policeRef, alert.ID)
		alert.PoliceNotified = true
		alert.PoliceReferenceNumber = policeRef
	}

	// Notify private security
	err = es.IntegrationSvc.NotifySecurity(alert, property)
	if err == nil {
		es.DB.Exec("UPDATE emergency_alerts SET security_notified = true WHERE id = $1", alert.ID)
		alert.SecurityNotified = true
	}

	// Notify host
	// TODO: Implement host notification via SMS/Email
}

// GetAlerts retrieves emergency alerts with filters
func (es *EmergencyService) GetAlerts(propertyID string, status string, limit int) ([]models.EmergencyAlert, error) {
	query := `SELECT id, property_id, guest_id, booking_id, sensor_id, alert_type, severity, status,
	          location_data, incident_timeline, police_notified, police_reference_number,
	          security_notified, resolved_at, created_at, updated_at
	          FROM emergency_alerts WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if propertyID != "" {
		query += fmt.Sprintf(" AND property_id = $%d", argPos)
		args = append(args, propertyID)
		argPos++
	}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, status)
		argPos++
	}

	query += " ORDER BY created_at DESC"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, limit)
	}

	rows, err := es.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch alerts: %w", err)
	}
	defer rows.Close()

	var alerts []models.EmergencyAlert
	for rows.Next() {
		var alert models.EmergencyAlert
		var locationJSON, timelineJSON []byte
		var resolvedAt sql.NullTime

		err := rows.Scan(
			&alert.ID, &alert.PropertyID, &alert.GuestID, &alert.BookingID, &alert.SensorID,
			&alert.AlertType, &alert.Severity, &alert.Status,
			&locationJSON, &timelineJSON,
			&alert.PoliceNotified, &alert.PoliceReferenceNumber,
			&alert.SecurityNotified, &resolvedAt,
			&alert.CreatedAt, &alert.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if len(locationJSON) > 0 {
			json.Unmarshal(locationJSON, &alert.LocationData)
		}
		if len(timelineJSON) > 0 {
			json.Unmarshal(timelineJSON, &alert.IncidentTimeline)
		}
		if resolvedAt.Valid {
			alert.ResolvedAt = &resolvedAt.Time
		}

		alerts = append(alerts, alert)
	}

	return alerts, nil
}

