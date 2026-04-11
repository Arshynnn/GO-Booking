package booking

import "errors"

// Error definitions with descriptive messages for common errors.
var (
	ErrorSeatAlreadyBooked = errors.New("seat already booked")
)

// Booking represents a confirmed seat reservation.
type Booking struct {
	ID      string
	MovieID string
	SeatID  string
	UserID  string
	Status  string
}

// BookingStore defines the interface for booking storage operations, including booking a seat and listing bookings for a movie.
type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
