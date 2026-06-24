CREATE TABLE IF NOT EXISTS tickets (
    id VARCHAR(255) PRIMARY KEY,
    source VARCHAR(255) NOT NULL,
    destination VARCHAR(255) NOT NULL,
    travel_date VARCHAR(255) NOT NULL,
    available_seats INTEGER NOT NULL DEFAULT 0,
    price NUMERIC(10,2) NOT NULL,
    ticket_type VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS bookings (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    ticket_id VARCHAR(255) NOT NULL,
    seats_booked INTEGER NOT NULL,
    booking_status VARCHAR(255) NOT NULL DEFAULT 'Active',
    booking_date TIMESTAMP NOT NULL,
    total_price NUMERIC(10,2) NOT NULL
);
