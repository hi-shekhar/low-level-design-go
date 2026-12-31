package dip

type InMemoryTripLedger struct {
	records []TripDispatchRecord
}

var _ TripLedger = (*InMemoryTripLedger)(nil)

func NewInMemoryTripLedger() *InMemoryTripLedger {
	return &InMemoryTripLedger{}
}

func (l *InMemoryTripLedger) Record(entry TripDispatchRecord) error {
	l.records = append(l.records, entry)
	return nil
}

func (l *InMemoryTripLedger) ListAll() []TripDispatchRecord {
	snapshot := make([]TripDispatchRecord, len(l.records))
	copy(snapshot, l.records)
	return snapshot
}
