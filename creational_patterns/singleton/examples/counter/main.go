package counter

type Singleton struct {
	count int
}

var instance *Singleton

func GetInstance() *Singleton {
	if instance == nil {
		instance = new(Singleton)
	}
	return instance
}
func (s *Singleton) AddOne() int {
	s.count++
	return s.count
}
