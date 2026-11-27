package rediscore

type Storage struct {
	store map[string]Value
}

func NewStorage() Storage {
	return Storage{store: make(map[string]Value)}
}

func (s Storage) getValue(key string) Value {
	val, ok := s.store[key]
	if !ok {
		return Value{Type: "nil"}
	}
	return val
}

func (s Storage) setValue(key string, valueIn Value) Value {
	s.store[key] = valueIn
	return Value{Type: "str", Str: "OK"}
}
