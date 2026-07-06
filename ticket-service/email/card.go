package email

import (
	"encoding/json"
	"fmt"
)

// BuildConfirmedCard returns Adaptive Card JSON for a confirmed booking.
// Includes ticket details in a FactSet and a destructive Cancel button.
func BuildConfirmedCard(bookingID, source, destination, travelDate, ticketType string,
	seatsBooked int, totalPrice float64, userEmail, baseURL, originator string) string {

	card := map[string]any{
		"$schema":          "http://adaptivecards.io/schemas/adaptive-card.json",
		"type":             "AdaptiveCard",
		"version":          "1.4",
		"hideOriginalBody": true,
		"originator":       originator,
		"body": []any{
			map[string]any{
				"type":   "TextBlock",
				"text":   "🎫 Booking Confirmation",
				"size":   "Large",
				"weight": "Bolder",
			},
			map[string]any{
				"type": "FactSet",
				"facts": []map[string]string{
					{"title": "Booking ID", "value": bookingID},
					{"title": "Route", "value": fmt.Sprintf("%s → %s", source, destination)},
					{"title": "Travel Date", "value": travelDate},
					{"title": "Ticket Type", "value": ticketType},
					{"title": "Seats", "value": fmt.Sprintf("%d", seatsBooked)},
					{"title": "Total Price", "value": fmt.Sprintf("$%.2f", totalPrice)},
				},
			},
			map[string]any{
				"type":   "TextBlock",
				"text":   "✅ Status: Confirmed",
				"color":  "Good",
				"weight": "Bolder",
			},
		},
		"actions": []any{
			map[string]any{
				"type":   "Action.Http",
				"title":  "Cancel Booking",
				"method": "POST",
				"url":    fmt.Sprintf("%s/api/v1/actionable/cancel", baseURL),
				"style":  "destructive",
				"body":   fmt.Sprintf(`{"bookingId":"%s","userEmail":"%s"}`, bookingID, userEmail),
				"headers": []map[string]string{
					{"name": "Content-Type", "value": "application/json"},
				},
			},
		},
	}

	data, _ := json.MarshalIndent(card, "", "  ")
	return string(data)
}

// BuildCancelledCard returns Adaptive Card JSON after successful cancellation.
// Same ticket details but with cancelled status and no actions.
func BuildCancelledCard(bookingID, source, destination, travelDate, ticketType string,
	seatsBooked int, totalPrice float64) string {

	card := map[string]any{
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body": []any{
			map[string]any{
				"type":   "TextBlock",
				"text":   "🎫 Booking Confirmation",
				"size":   "Large",
				"weight": "Bolder",
			},
			map[string]any{
				"type": "FactSet",
				"facts": []map[string]string{
					{"title": "Booking ID", "value": bookingID},
					{"title": "Route", "value": fmt.Sprintf("%s → %s", source, destination)},
					{"title": "Travel Date", "value": travelDate},
					{"title": "Ticket Type", "value": ticketType},
					{"title": "Seats", "value": fmt.Sprintf("%d", seatsBooked)},
					{"title": "Total Price", "value": fmt.Sprintf("$%.2f", totalPrice)},
				},
			},
			map[string]any{
				"type":   "TextBlock",
				"text":   "❌ Status: Cancelled",
				"color":  "Attention",
				"weight": "Bolder",
			},
			map[string]any{
				"type":     "TextBlock",
				"text":     "Your booking has been cancelled. Seats have been refunded.",
				"isSubtle": true,
			},
		},
		"actions": []any{},
	}

	data, _ := json.MarshalIndent(card, "", "  ")
	return string(data)
}

// BuildErrorCard returns Adaptive Card JSON for displaying an error message.
func BuildErrorCard(message string) string {
	card := map[string]any{
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body": []any{
			map[string]any{
				"type":   "TextBlock",
				"text":   "⚠️ Could not cancel booking",
				"color":  "Attention",
				"weight": "Bolder",
			},
			map[string]any{
				"type":     "TextBlock",
				"text":     message,
				"isSubtle": true,
			},
		},
		"actions": []any{},
	}

	data, _ := json.MarshalIndent(card, "", "  ")
	return string(data)
}
