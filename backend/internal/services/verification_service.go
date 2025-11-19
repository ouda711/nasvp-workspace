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

// VerificationService handles identity verification for owners and guests
type VerificationService struct {
	DB              *sql.DB
	IntegrationSvc  *integrations.IntegrationService
}

// NewVerificationService creates a new verification service
func NewVerificationService(db *sql.DB) *VerificationService {
	return &VerificationService{
		DB:             db,
		IntegrationSvc: integrations.NewIntegrationService(db),
	}
}

// VerifyPropertyOwner performs comprehensive verification of a property owner
func (vs *VerificationService) VerifyPropertyOwner(ownerID string) error {
	// Get owner details
	var owner models.PropertyOwner
	query := `SELECT id, national_id, passport_number, kra_pin, full_name, email, phone_number, 
	          police_clearance_id, verification_status 
	          FROM property_owners WHERE id = $1`
	
	err := vs.DB.QueryRow(query, ownerID).Scan(
		&owner.ID, &owner.NationalID, &owner.PassportNumber, &owner.KRAPIN,
		&owner.FullName, &owner.Email, &owner.PhoneNumber, &owner.PoliceClearanceID,
		&owner.VerificationStatus,
	)
	if err != nil {
		return fmt.Errorf("failed to fetch property owner: %w", err)
	}

	// Step 1: Verify National ID/Passport via eCitizen
	if owner.NationalID != "" {
		verified, err := vs.IntegrationSvc.VerifyECitizenID(owner.NationalID, owner.FullName)
		if err != nil || !verified {
			return fmt.Errorf("eCitizen verification failed: %w", err)
		}
	}

	// Step 2: Verify KRA PIN
	kraVerified, err := vs.IntegrationSvc.VerifyKRAPIN(owner.KRAPIN, owner.NationalID)
	if err != nil || !kraVerified {
		return fmt.Errorf("KRA verification failed: %w", err)
	}

	// Step 3: Verify Police Clearance (if provided)
	if owner.PoliceClearanceID != "" {
		policeVerified, err := vs.IntegrationSvc.VerifyPoliceClearance(owner.PoliceClearanceID, owner.NationalID)
		if err != nil || !policeVerified {
			return fmt.Errorf("police clearance verification failed: %w", err)
		}
	}

	// Step 4: Verify Phone Number via NTSA/M-Pesa database
	phoneVerified, err := vs.IntegrationSvc.VerifyPhoneNumber(owner.PhoneNumber)
	if err != nil || !phoneVerified {
		return fmt.Errorf("phone number verification failed: %w", err)
	}

	// Update verification status
	updateQuery := `UPDATE property_owners SET verification_status = 'verified', updated_at = $1 WHERE id = $2`
	_, err = vs.DB.Exec(updateQuery, time.Now(), ownerID)
	if err != nil {
		return fmt.Errorf("failed to update verification status: %w", err)
	}

	return nil
}

// VerifyGuest performs KYC verification for guests
func (vs *VerificationService) VerifyGuest(guestID string, idImageData []byte, selfieImageData []byte) error {
	// Get guest details
	var guest models.Guest
	query := `SELECT id, national_id, passport_number, full_name, email, phone_number, verification_status 
	          FROM guests WHERE id = $1`
	
	err := vs.DB.QueryRow(query, guestID).Scan(
		&guest.ID, &guest.NationalID, &guest.PassportNumber, &guest.FullName,
		&guest.Email, &guest.PhoneNumber, &guest.VerificationStatus,
	)
	if err != nil {
		return fmt.Errorf("failed to fetch guest: %w", err)
	}

	// Step 1: OCR scan of ID/Passport
	ocrData, err := vs.IntegrationSvc.OCRScanID(idImageData)
	if err != nil {
		return fmt.Errorf("OCR scan failed: %w", err)
	}

	// Verify OCR data matches provided details
	if guest.NationalID != "" && ocrData["national_id"] != guest.NationalID {
		return fmt.Errorf("ID mismatch: OCR extracted ID does not match provided ID")
	}

	// Step 2: Facial match verification (selfie → ID match)
	facialMatch, err := vs.IntegrationSvc.VerifyFacialMatch(idImageData, selfieImageData)
	if err != nil || !facialMatch {
		return fmt.Errorf("facial verification failed: %w", err)
	}

	// Step 3: Live facial liveness test
	livenessPassed, err := vs.IntegrationSvc.VerifyLiveness(selfieImageData)
	if err != nil || !livenessPassed {
		return fmt.Errorf("liveness test failed: %w", err)
	}

	// Step 4: Phone number verification
	phoneVerified, err := vs.IntegrationSvc.VerifyPhoneNumber(guest.PhoneNumber)
	if err != nil || !phoneVerified {
		return fmt.Errorf("phone number verification failed: %w", err)
	}

	// Store OCR data and update verification status
	ocrJSON, _ := json.Marshal(ocrData)
	updateQuery := `UPDATE guests SET 
		verification_status = 'verified', 
		facial_verified = true,
		id_ocr_data = $1,
		updated_at = $2 
		WHERE id = $3`
	
	_, err = vs.DB.Exec(updateQuery, string(ocrJSON), time.Now(), guestID)
	if err != nil {
		return fmt.Errorf("failed to update guest verification: %w", err)
	}

	return nil
}

