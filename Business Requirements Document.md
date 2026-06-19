
# Business Requirements Document (BRD)

## Project Name

Ticket Booking Application

## Version

1.0

## Prepared By

Business Analysis Team

## Date

June 2026

# 1. Executive Summary

The Ticket Booking Application is a web-based platform that enables users to register, manage their profiles, book tickets, view bookings, and cancel tickets. The application will follow a microservices architecture with separate services for User Management and Ticket Management.
The frontend will be developed using React.js, while backend services will be developed using Go (Golang). The system will provide a secure, scalable, and responsive user experience.

# 2. Business Objective

The primary objectives of the application are:
Enable users to register and maintain profiles.
Allow users to search and book available tickets.
Allow users to view booking history.
Allow users to cancel booked tickets.
Provide a scalable architecture through independent services.
Ensure secure authentication and authorization.

# 3. Scope

## In Scope

### User Management

User Registration
User Login
User Authentication
Profile View
Profile Update
Password Change

### Ticket Management

Search Available Tickets
View Ticket Details
Ticket Booking
View Booked Tickets
Ticket Cancellation

### System Features

REST APIs
JWT Authentication
Role-based Access Control
Audit Logging
Error Handling
Notification Support (Future Enhancement)

## Out of Scope

Payment Gateway Integration
Refund Processing
Admin Portal
Mobile Application

# 4. Stakeholders

# 5. Functional Requirements

## 5.1 User Registration

### Description

Users should be able to create an account.

### Inputs

First Name
Last Name
Email
Phone Number
Password

### Validation

Email must be unique.
Password must contain minimum 8 characters.
Phone number must be valid.

### Expected Outcome

User account created successfully.

## 5.2 User Login

### Description

Registered users can log in.

### Inputs

Email
Password

### Expected Outcome

JWT token generated.
User redirected to dashboard.

## 5.3 View Profile

### Description

Users can view their profile details.

### Information Displayed

User ID
Name
Email
Phone Number
Registration Date

## 5.4 Update Profile

### Description

Users can update profile information.

### Editable Fields

First Name
Last Name
Phone Number

### Non-editable Fields

User ID
Email

### Expected Outcome

Profile updated successfully.

## 5.5 Search Tickets

### Description

Users can search available tickets.

### Search Criteria

Source
Destination
Date
Ticket Type

### Expected Outcome

List of available tickets displayed.

## 5.6 Book Ticket

### Description

Users can book a ticket.

### Inputs

Ticket ID
Number of Seats

### Validation

User must be authenticated.
Seats must be available.

### Expected Outcome

Booking created successfully.

## 5.7 View Bookings

### Description

Users can view all their bookings.

### Information Displayed

Booking ID
Ticket Details
Booking Date
Booking Status

## 5.8 Cancel Ticket

### Description

Users can cancel an existing booking.

### Validation

Booking must belong to logged-in user.
Booking status should be Active.

### Expected Outcome

Booking status changed to Cancelled.
Seat inventory updated.

# 6. Non-Functional Requirements

## Performance

API response time < 2 seconds.
Support 10,000 concurrent users.

## Security

JWT-based authentication.
Password encryption using bcrypt.
HTTPS communication.

## Scalability

Independent deployment of services.
Horizontal scaling support.

## Availability

99.9% uptime.

## Logging

Centralized application logging.
Audit trail for bookings and cancellations.

# 7. System Architecture

## Frontend

Technology: React.js
Modules:
Login Page
Registration Page
User Profile
Ticket Search
Ticket Booking
Booking History
Cancellation Screen

## Backend

Technology: Go (Golang)
Architecture Style:
Microservices
REST APIs

### Service 1: User Management Service

Responsibilities:
Registration
Login
JWT Token Generation
Profile Management
User Validation
Database Tables:

#### Users

APIs:
POST /api/users/register
POST /api/users/login
GET /api/users/profile
PUT /api/users/profile
POST /api/users/change-password

### Service 2: Ticket Management Service

Responsibilities:
Ticket Search
Ticket Booking
Booking History
Ticket Cancellation
Database Tables:

#### Tickets

#### Bookings

APIs:
GET /api/tickets/search
GET /api/tickets/{id}
POST /api/bookings
GET /api/bookings
GET /api/bookings/{id}
PUT /api/bookings/{id}/cancel

# 8. Integration Requirements

## Authentication Flow

User logs in through User Management Service.
JWT token generated.
React application stores token securely.
Ticket Management Service validates JWT before processing requests.

## Service Communication

REST API communication.
JWT token propagation.
Shared API Gateway (Optional).

# 9. Assumptions

Users must register before booking tickets.
Each booking is linked to a single user.
Email addresses are unique.
Ticket inventory is maintained in Ticket Management Service.

# 10. Future Enhancements

Payment Gateway Integration
Email Notifications
SMS Notifications
Admin Dashboard
Ticket Refund Management
Mobile Applications (Android/iOS)

# 11. Success Criteria

Users can register and log in successfully.
Users can update profiles.
Users can search and book tickets.
Users can view booking history.
Users can cancel tickets successfully.
Services operate independently without impacting each other.

| Stakeholder | Responsibility |
| --- | --- |
| End User | Register, manage profile, book tickets |
| Product Owner | Business requirements approval |
| Development Team | Application development |
| QA Team | Testing and validation |
| Operations Team | Deployment and monitoring |

| Field |
| --- |
| user_id |
| first_name |
| last_name |
| email |
| phone |
| password_hash |
| created_at |
| updated_at |

| Field |
| --- |
| ticket_id |
| source |
| destination |
| travel_date |
| available_seats |
| price |

| Field |
| --- |
| booking_id |
| user_id |
| ticket_id |
| seats_booked |
| booking_status |
| booking_date |
