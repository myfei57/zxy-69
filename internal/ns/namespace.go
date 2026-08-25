package ns

type Station struct {
	ID          string
	Name        string
	StoragePath string
	Location    Location
	Capacity    Capacity
}

func NewStation(id string, name string, storagePath string) Station {
	return Station{ID: id, Name: name, StoragePath: storagePath}
}

func (s *Station) SetLocation(location Location) {
	s.Location = location
}

func (s *Station) SetCapacity(capacity Capacity) {
	s.Capacity = capacity
}

func (s Station) Validate() []string {
	problems := make([]string, 0)
	if s.ID == "" {
		problems = append(problems, "station id is empty")
	}
	if s.Name == "" {
		problems = append(problems, "station name is empty")
	}
	if !s.Location.Valid() {
		problems = append(problems, "station location is invalid")
	}
	if s.Capacity.DailyKilograms <= 0 {
		problems = append(problems, "station daily capacity is not positive")
	}
	return problems
}
