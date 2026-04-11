package booking

// Service provides methods for booking seats. It relies on a BookingStore to manage the underlying data storage and retrieval.
type Service struct {
	store BookingStore
}

// NewService creates a new instance of the booking Service with the provided BookingStore.
func NewService(store BookingStore) *Service {
	return &Service{store}
}

// Book attempts to book a seat. It returns an error if the seat is already booked.
func (s *Service) Book(b Booking) error {
	return s.store.Book(b)
}
