package email

import "fmt"

// BuildHTMLBody wraps an Adaptive Card JSON string in the HTML envelope that Outlook
// requires to render it as an actionable message.
//
// Per Microsoft's documentation, the <script type="application/adaptivecard+json">
// tag MUST be placed in the <head> of the email's HTML body. Outlook clients that
// support Actionable Messages render the interactive card; all other clients fall
// back to the <body> content.
func BuildHTMLBody(bookingID, cardJSON string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <script type="application/adaptivecard+json">
%s
  </script>
</head>
<body>
  <p>Your ticket has been booked! Booking ID: %s.</p>
  <p>If your email client does not display the interactive card above,
     please visit the booking portal directly to manage your booking.</p>
</body>
</html>`, cardJSON, bookingID)
}
