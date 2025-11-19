# NASVP - National Airbnb Safety & Verification Platform

A centralized digital safety system that integrates property owner verification, guest identity verification, smart access control, emergency detection, and law-enforcement collaboration.

## 🎯 Overview

NASVP is a comprehensive platform designed to enhance safety and security in short-term rental properties (Airbnbs) by:

- **Secure Digital Onboarding**: Property owners and guests go through comprehensive KYC verification
- **Smart Access Control**: Time-limited access codes linked to verified identities
- **IoT Safety Sensors**: Noise, motion, and panic button sensors for early threat detection
- **Rapid Response System**: Automatic alerts to police and security services
- **Incident Replay**: Secure evidence compilation for investigations
- **Building Compliance**: Dashboard for apartment managers to monitor all Airbnbs
- **AI Safety Scores**: Machine learning-based safety ratings for each property

## 🏗️ Architecture

### Backend (Go)
- **Framework**: Go with Gorilla Mux
- **Database**: PostgreSQL
- **Services**: Verification, Access Control, Emergency Response, Safety Scoring
- **Integrations**: eCitizen, KRA, NTSA, Police (stubbed for development)

### Frontend (Next.js)
- **Framework**: Next.js 16 with React 19
- **Styling**: Tailwind CSS
- **Features**: Property owner registration, Guest KYC, Dashboard

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 12+
- Node.js 18+
- npm or yarn

### Backend Setup

1. Navigate to backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables (create `.env` file):
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=nasvp
DB_SSLMODE=disable
PORT=8080
```

4. Create database:
```bash
createdb nasvp
```

5. Run migrations:
```bash
psql -U postgres -d nasvp -f migrations/001_initial_schema.sql
```

6. Start the server:
```bash
go run main.go
```

The API will be available at `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Set up environment variables (create `.env.local` file):
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

4. Start the development server:
```bash
npm run dev
```

The frontend will be available at `http://localhost:3000`

## 📡 API Endpoints

### Property Owners
- `POST /api/v1/property-owners` - Register property owner
- `GET /api/v1/property-owners/{id}` - Get property owner
- `POST /api/v1/property-owners/{id}/verify` - Verify property owner

### Guests
- `POST /api/v1/guests` - Register guest
- `POST /api/v1/guests/verify` - Verify guest (KYC)
- `GET /api/v1/guests/{id}` - Get guest

### Properties
- `POST /api/v1/properties` - Register property
- `GET /api/v1/properties/{id}` - Get property
- `GET /api/v1/properties` - List properties
- `GET /api/v1/properties/{id}/safety-score` - Get safety score

### Access Control
- `POST /api/v1/access/generate-code` - Generate access code
- `POST /api/v1/access/log` - Log access event
- `GET /api/v1/access/history/{propertyId}` - Get access history

### Emergency
- `POST /api/v1/emergency/panic` - Trigger panic button
- `GET /api/v1/emergency/alerts` - Get emergency alerts

### Safety Ratings
- `POST /api/v1/safety-ratings` - Create safety rating

### Buildings
- `POST /api/v1/buildings` - Register building
- `GET /api/v1/buildings/{buildingId}/properties` - Get building properties
- `GET /api/v1/buildings/{buildingId}/compliance` - Get compliance records

## 🔐 Security Features

1. **Property Owner Verification**:
   - National ID/Passport verification via eCitizen
   - KRA PIN verification
   - Police clearance check
   - Phone number verification via NTSA/M-Pesa database

2. **Guest KYC**:
   - OCR scan of ID documents
   - Facial match verification (ID photo vs selfie)
   - Live facial liveness detection
   - Phone number verification

3. **Access Control**:
   - Time-limited access codes
   - Entry/exit logging with device fingerprinting
   - No KYC = No access

4. **Emergency Response**:
   - Panic button alerts
   - IoT sensor alerts (noise, motion, deadbolt)
   - Automatic police and security notification
   - Incident timeline compilation

## 📊 Safety Score Calculation

The AI safety score (0-5) is calculated based on:
- Host verification strength (20%)
- Past incidents (30% - negative impact)
- Building risk level (15%)
- Neighborhood crime database (20%)
- Guest behavior patterns (15%)

## 🗄️ Database Schema

The database includes tables for:
- Property owners
- Guests
- Properties
- Buildings
- Bookings
- Access logs
- IoT sensors and readings
- Emergency alerts
- Safety ratings
- Building compliance records
- Access codes
- Integration logs

See `backend/migrations/001_initial_schema.sql` for full schema.

## 🔌 Integrations (Stubbed)

The following integrations are stubbed for development and need to be implemented:
- **eCitizen**: National ID/Passport verification
- **KRA**: Tax PIN verification
- **NTSA/M-Pesa**: Phone number verification
- **Police**: Emergency notifications and clearance verification
- **County Licensing**: Airbnb permit management

## 📝 Development Status

✅ Completed:
- Database schema and migrations
- Backend API handlers
- Service layer (verification, access control, emergency, safety scoring)
- Frontend registration and verification flows
- Dashboard components

🚧 In Progress:
- Government API integrations
- IoT sensor integration
- Mobile app development

## 📄 License

This project is part of the NASVP initiative for enhancing safety in short-term rentals.

## 🤝 Contributing

This is a private project. For contributions, please contact the project maintainers.
