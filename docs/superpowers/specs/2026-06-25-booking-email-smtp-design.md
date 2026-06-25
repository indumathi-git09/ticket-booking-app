# Booking Confirmation Email Design

**Date:** 2026-06-25
**Status:** Approved

## Goal

Send a booking confirmation email via SMTP when a ticket is booked.

## SMTP Configuration

- Provider: Outlook (Office365)
- Host: `smtp.office365.com`, Port: `587`, STARTTLS
- From: `indumathi@neelitech.com`
- Credentials loaded from env vars with defaults

## Architecture

New `email` package in ticket-service. `BookingService` gains an `email.Sender` dependency. After a successful `bookingRepo.Create()`, it calls `sender.SendBookingConfirmation()` with booking details and user email. Email failures are logged but do not fail the booking.

User email flows from JWT claims (middleware) → handler → service via a new `userEmail` parameter.

## Email Content

Plain text confirmation:

```
Subject: Booking Confirmation - [Booking ID]

Your ticket has been booked!

Booking ID: [id]
Route: [source] → [destination]
Travel Date: [date]
Ticket Type: [type]
Seats: [count]
Total Price: $[price]

Thank you for booking with us!
```

## Files Changed

| File | Change |
|---|---|
| `ticket-service/config/config.go` | Add SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM |
| `ticket-service/email/email.go` | New — Sender struct, Connect, SendBookingConfirmation |
| `ticket-service/services/booking_service.go` | Add email.Sender dependency, send after booking |
| `ticket-service/handlers/booking_handler.go` | Pass user email from JWT claims |
| `ticket-service/main.go` | Wire email sender |
