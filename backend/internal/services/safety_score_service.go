package services

import (
	"database/sql"
	"fmt"
	"math"
)

// SafetyScoreService calculates AI safety scores for properties
type SafetyScoreService struct {
	DB *sql.DB
}

// NewSafetyScoreService creates a new safety score service
func NewSafetyScoreService(db *sql.DB) *SafetyScoreService {
	return &SafetyScoreService{DB: db}
}

// CalculateSafetyScore calculates a comprehensive safety score for a property
func (sss *SafetyScoreService) CalculateSafetyScore(propertyID string) (float64, error) {
	var score float64 = 5.0 // Start with perfect score

	// Factor 1: Host verification strength (20% weight)
	hostScore, err := sss.getHostVerificationScore(propertyID)
	if err != nil {
		return 0, fmt.Errorf("failed to get host verification score: %w", err)
	}
	score += hostScore * 0.2

	// Factor 2: Past incidents (30% weight) - negative impact
	incidentScore, err := sss.getIncidentScore(propertyID)
	if err != nil {
		return 0, fmt.Errorf("failed to get incident score: %w", err)
	}
	score += incidentScore * 0.3

	// Factor 3: Building risk level (15% weight)
	buildingScore, err := sss.getBuildingRiskScore(propertyID)
	if err != nil {
		return 0, fmt.Errorf("failed to get building risk score: %w", err)
	}
	score += buildingScore * 0.15

	// Factor 4: Neighborhood crime database (20% weight)
	neighborhoodScore, err := sss.getNeighborhoodScore(propertyID)
	if err != nil {
		return 0, fmt.Errorf("failed to get neighborhood score: %w", err)
	}
	score += neighborhoodScore * 0.2

	// Factor 5: Guest behavior patterns (15% weight)
	guestBehaviorScore, err := sss.getGuestBehaviorScore(propertyID)
	if err != nil {
		return 0, fmt.Errorf("failed to get guest behavior score: %w", err)
	}
	score += guestBehaviorScore * 0.15

	// Ensure score is between 0 and 5
	score = math.Max(0, math.Min(5, score))

	// Update property safety score
	updateQuery := `UPDATE properties SET safety_score = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err = sss.DB.Exec(updateQuery, score, propertyID)
	if err != nil {
		return 0, fmt.Errorf("failed to update safety score: %w", err)
	}

	return score, nil
}

// getHostVerificationScore calculates score based on host verification
func (sss *SafetyScoreService) getHostVerificationScore(propertyID string) (float64, error) {
	var ownerID string
	var verificationStatus string
	
	err := sss.DB.QueryRow(
		"SELECT owner_id FROM properties WHERE id = $1", propertyID,
	).Scan(&ownerID)
	if err != nil {
		return 0, err
	}

	err = sss.DB.QueryRow(
		"SELECT verification_status FROM property_owners WHERE id = $1", ownerID,
	).Scan(&verificationStatus)
	if err != nil {
		return 0, err
	}

	switch verificationStatus {
	case "verified":
		return 1.0, nil
	case "pending":
		return 0.5, nil
	case "rejected":
		return 0.0, nil
	default:
		return 0.0, nil
	}
}

// getIncidentScore calculates score based on past incidents (negative impact)
func (sss *SafetyScoreService) getIncidentScore(propertyID string) (float64, error) {
	var criticalCount, highCount, mediumCount int
	
	query := `SELECT 
		COUNT(*) FILTER (WHERE severity = 'critical'),
		COUNT(*) FILTER (WHERE severity = 'high'),
		COUNT(*) FILTER (WHERE severity = 'medium')
		FROM emergency_alerts 
		WHERE property_id = $1 AND status != 'false_alarm'
		AND created_at >= NOW() - INTERVAL '6 months'`
	
	err := sss.DB.QueryRow(query, propertyID).Scan(&criticalCount, &highCount, &mediumCount)
	if err != nil {
		return 0, err
	}

	// Calculate penalty
	penalty := float64(criticalCount)*1.0 + float64(highCount)*0.5 + float64(mediumCount)*0.2
	score := math.Max(0, 1.0-penalalty*0.2) // Max 1.0, reduce by 0.2 per penalty point

	return score, nil
}

// getBuildingRiskScore calculates score based on building compliance
func (sss *SafetyScoreService) getBuildingRiskScore(propertyID string) (float64, error) {
	var buildingID sql.NullString
	err := sss.DB.QueryRow(
		"SELECT building_id FROM properties WHERE id = $1", propertyID,
	).Scan(&buildingID)
	if err != nil || !buildingID.Valid {
		return 0.5, nil // Default if no building
	}

	var complianceStatus string
	err = sss.DB.QueryRow(
		"SELECT compliance_status FROM buildings WHERE id = $1", buildingID.String,
	).Scan(&complianceStatus)
	if err != nil {
		return 0.5, nil
	}

	switch complianceStatus {
	case "approved":
		return 1.0, nil
	case "pending":
		return 0.7, nil
	case "rejected":
		return 0.3, nil
	default:
		return 0.5, nil
	}
}

// getNeighborhoodScore calculates score based on neighborhood crime data
// TODO: Integrate with actual crime database
func (sss *SafetyScoreService) getNeighborhoodScore(propertyID string) (float64, error) {
	var city, county string
	err := sss.DB.QueryRow(
		"SELECT city, county FROM properties WHERE id = $1", propertyID,
	).Scan(&city, &county)
	if err != nil {
		return 0.5, nil
	}

	// Stub implementation - in production, query crime database
	// For now, return a default score based on city
	// High-risk cities get lower scores
	highRiskCities := map[string]bool{
		"Nairobi": true,
		"Nakuru":  true,
		"Eldoret": true,
		"Kisumu":  true,
	}

	if highRiskCities[city] {
		return 0.6, nil // Slightly lower for high-risk cities
	}

	return 0.8, nil // Default for other cities
}

// getGuestBehaviorScore calculates score based on guest behavior patterns
func (sss *SafetyScoreService) getGuestBehaviorScore(propertyID string) (float64, error) {
	// Get average safety rating from guests
	var avgRating sql.NullFloat64
	query := `SELECT AVG(rating) FROM safety_ratings 
	          WHERE property_id = $1 
	          AND incident_type IN ('safety', 'suspicious', 'guest_behavior')
	          AND created_at >= NOW() - INTERVAL '6 months'`
	
	err := sss.DB.QueryRow(query, propertyID).Scan(&avgRating)
	if err != nil || !avgRating.Valid {
		return 0.7, nil // Default if no ratings
	}

	// Convert 1-5 rating to 0-1 score
	score := avgRating.Float64 / 5.0
	return score, nil
}

