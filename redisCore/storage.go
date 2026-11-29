package rediscore

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Storage struct {
	mu    sync.Mutex
	store map[string]StorageValue
}

type StorageValue struct {
	val       Value
	isExpires bool
	expires   time.Time
}

func NewStorage() *Storage {
	return &Storage{store: make(map[string]StorageValue), mu: sync.Mutex{}}
}

func (s *Storage) getValue(key string) Value {
	s.mu.Lock()
	val, ok := s.store[key]
	if !ok {
		return Value{Type: "nil"}
	}

	if val.isExpires {
		if time.Now().Compare(val.expires) == 1 {
			delete(s.store, key)
			return Value{Type: "nil"}
		}
	}
	s.mu.Unlock()
	return val.val
}

func ConvertTime(typ string, duration string) (time.Duration, error) {
	resTyp := strings.ToLower(typ)
	durationInt, err := strconv.Atoi(duration)
	if err != nil {
		return -1, err
	}
	switch resTyp {
	case "px":
		return time.Millisecond * time.Duration(durationInt), nil
	case "ex":
		return time.Second * time.Duration(durationInt), nil
	}
	return -1, errors.New("invalid time type")
}

func (s *Storage) setValue(key string, valueIn Value, expiresIn time.Duration) Value {
	s.mu.Lock()
	if expiresIn == -1 {
		s.store[key] = StorageValue{val: valueIn, isExpires: false}
	} else {

		s.store[key] = StorageValue{val: valueIn, expires: time.Now().Add(expiresIn), isExpires: true}
	}
	s.mu.Unlock()
	return Value{Type: "str", Str: "OK"}
}
