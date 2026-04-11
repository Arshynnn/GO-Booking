package booking

// MemoryStore is an in-memory implementation of the BookingStore interface. It is not thread-safe and is intended for testing purposes only.
type MemoryStore struct {
	bookings map[string]Booking
}

// NewMemoryStore creates a new instance of MemoryStore with an initialized bookings map.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}

// Book attempts to book a seat. It returns an error if the seat is already booked.
func (s *MemoryStore) Book(b Booking) error {
	if _, exists := s.bookings[b.SeatID]; exists {
		return ErrorSeatAlreadyBooked
	}

	s.bookings[b.SeatID] = b
	return nil
}

// ListBookings returns a list of all bookings for a given movie ID.
func (s *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}
