# Actionable Message Card for Booking Confirmation & Cancel

**Date:** 2026-07-03
**Status:** Approved

## Problem

Booking confirmation emails are plain text. Users must log into the web app to cancel a booking. We want to embed an interactive Adaptive Card in the confirmation email so users can cancel directly from Outlook with one click.

## Solution

Replace the plain-text confirmation email with an HTML email containing an Outlook Actionable Message Adaptive Card. The card shows ticket details and a Cancel button. When clicked, Outlook POSTs back to the ticket-service, which cancels the booking and returns an updated card (showing "Cancelled" status) that replaces the original card in-place.

## Architecture

```
Booking Created → SendBookingConfirmation() → HTML email with Adaptive Card
                                                        ↓
User clicks Cancel in Outlook → POST /api/v1/actionable/cancel?token=SECRET
                                Body: { bookingId, userEmail }
                                        ↓
Server cancels booking, refunds seats → Returns updated card with "Cancelled" status
                                        ↓
Outlook replaces card in-place via CARD-UPDATE-IN-BODY header
```

## New Files

| File | Purpose |
|------|---------|
| `ticket-service/email/card.go` | Adaptive Card JSON builder — confirmed, cancelled, and error card functions |
| `ticket-service/email/html.go` | HTML envelope wrapper — wraps card JSON in `<script type="application/adaptivecard+json">` for Outlook |
| `ticket-service/handlers/actionable_handler.go` | HTTP handler for cancel callback from Outlook Actionable Message |

## Modified Files

| File | Change |
|------|--------|
| `ticket-service/email/email.go` | `SendBookingConfirmation` switches to HTML content type, uses `card.go` + `html.go` |
| `ticket-service/main.go` | Passes baseURL/originator to sender; registers actionable routes (unauthenticated, token-guarded) |
| `ticket-service/config/config.go` | Adds `ActionToken`, `ActionableOriginator`, `BaseURL` config vars |

## Config Additions

```go
// New fields in Config struct
BaseURL              string // Public URL of the ticket-service (e.g., https://ticket.example.com)
ActionToken          string // Secret token for callback auth (empty = disabled)
ActionableOriginator string // Microsoft developer dashboard GUID for actionable messages
```

Environment variables: `BASE_URL`, `ACTION_TOKEN`, `ACTIONABLE_ORIGINATOR`.

## Adaptive Card Design

### Confirmed Card (sent in email)

```json
{
  "$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
  "type": "AdaptiveCard",
  "version": "1.4",
  "hideOriginalBody": true,
  "originator": "<ACTIONABLE_ORIGINATOR_GUID>",
  "body": [
    {
      "type": "TextBlock",
      "text": "🎫 Booking Confirmation",
      "size": "Large",
      "weight": "Bolder"
    },
    {
      "type": "FactSet",
      "facts": [
        { "title": "Booking ID", "value": "<bookingID>" },
        { "title": "Route", "value": "<source> → <destination>" },
        { "title": "Travel Date", "value": "<travelDate>" },
        { "title": "Ticket Type", "value": "<ticketType>" },
        { "title": "Seats", "value": "<seatsBooked>" },
        { "title": "Total Price", "value": "$<totalPrice>" }
      ]
    },
    {
      "type": "TextBlock",
      "text": "✅ Status: Confirmed",
      "color": "Good",
      "weight": "Bolder"
    }
  ],
  "actions": [
    {
      "type": "Action.Http",
      "title": "Cancel Booking",
      "method": "POST",
      "url": "<BASE_URL>/api/v1/actionable/cancel?token=<ACTION_TOKEN>",
      "style": "destructive",
      "body": "{\"bookingId\":\"<bookingID>\",\"userEmail\":\"<userEmail>\"}",
      "headers": [
        { "name": "Content-Type", "value": "application/json" }
      ]
    }
  ]
}
```

### Cancelled Card (returned after cancel click)

```json
{
  "$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
  "type": "AdaptiveCard",
  "version": "1.4",
  "body": [
    { "type": "TextBlock", "text": "🎫 Booking Confirmation", "size": "Large", "weight": "Bolder" },
    {
      "type": "FactSet",
      "facts": [/* same ticket details */]
    },
    {
      "type": "TextBlock",
      "text": "❌ Status: Cancelled",
      "color": "Attention",
      "weight": "Bolder"
    },
    {
      "type": "TextBlock",
      "text": "Your booking has been cancelled. Seats have been refunded.",
      "isSubtle": true
    }
  ],
  "actions": []
}
```

### Error Card

```json
{
  "type": "AdaptiveCard",
  "version": "1.4",
  "body": [
    { "type": "TextBlock", "text": "⚠️ Could not cancel booking", "color": "Attention", "weight": "Bolder" },
    { "type": "TextBlock", "text": "<error message>", "isSubtle": true }
  ],
  "actions": []
}
```

## Callback Handler Design

**Endpoint:** `POST /api/v1/actionable/cancel?token=<ACTION_TOKEN>`

**Authentication:** Token-based via query parameter. No JWT — the user acts from their email, not the web app.

**Request body** (sent by Outlook on button click):
```json
{
  "bookingId": "BK-12345",
  "userEmail": "user@example.com"
}
```

**Handler logic:**
1. Validate `token` query parameter
2. Parse `bookingId` and `userEmail` from JSON body
3. Look up booking by ID
4. Verify `userEmail` matches the booking's user (authorization)
5. Check booking is not already cancelled
6. Cancel booking, refund seats to ticket
7. Return HTTP 200 with `CARD-UPDATE-IN-BODY: true` header + cancelled card JSON

**Error handling — always HTTP 200:** Outlook only renders card updates on HTTP 200. Errors are shown inside the card:
- Booking not found → error card with "Booking not found"
- Already cancelled → error card with "This booking is already cancelled"
- User mismatch → error card with "You can only cancel your own bookings"
- Server error → error card with "Something went wrong. Please try again."

## Email Body HTML Envelope

```html
<!DOCTYPE html>
<html>
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <script type="application/adaptivecard+json">
  <CARD_JSON_HERE>
  </script>
</head>
<body>
  <p>Your ticket has been booked! Booking ID: <bookingID>.</p>
  <p>If your email client does not display the interactive card above,
     please visit the booking portal directly.</p>
</body>
</html>
```

## Card Builder Functions (card.go)

```go
// BuildConfirmedCard returns Adaptive Card JSON for a confirmed booking.
func BuildConfirmedCard(bookingID, source, destination, travelDate, ticketType string,
    seatsBooked int, totalPrice float64, userEmail, baseURL, originator string) string

// BuildCancelledCard returns Adaptive Card JSON after successful cancellation.
func BuildCancelledCard(bookingID, source, destination, travelDate, ticketType string,
    seatsBooked int, totalPrice float64) string

// BuildErrorCard returns Adaptive Card JSON for error display.
func BuildErrorCard(message string) string
```

## Actionable Handler (actionable_handler.go)

```go
type ActionableHandler struct {
    bookingService *services.BookingService
    ticketRepo     repository.TicketRepositoryInterface
    token          string
}

// Cancel handles POST /api/v1/actionable/cancel
func (h *ActionableHandler) Cancel(c *gin.Context)

// writeCardUpdate sends an Adaptive Card response with CARD-UPDATE-IN-BODY header.
func (h *ActionableHandler) writeCardUpdate(c *gin.Context, cardJSON string)
```

## Route Registration (main.go)

```go
// Unauthenticated group — callable from Outlook Actionable Message
actionable := r.Group("/api/v1/actionable")
{
    actionable.POST("/cancel", actionableHandler.Cancel)
}
// Token guard is applied inside the handler (skips if token is empty for local dev).
```

## Prerequisites

1. **Microsoft Actionable Messages developer registration** — the `originator` GUID must be registered at https://outlook.office.com/actionable-messages/developer for the card to render in Outlook.
2. **Public URL** — the ticket-service must be accessible from the internet (ngrok, Azure, etc.) so Outlook can POST the cancel callback.
