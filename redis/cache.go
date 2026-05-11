package redis

import (
	"encoding/json"
	"time"
)

type Cache[T any] interface {
	SetJSON(key string, value *T, expiration time.Duration) error
	GetJSON(key string) (*T, error)
	SetJSONList(key string, values []*T, expiration time.Duration) error
	GetJSONList(key string) ([]*T, error)
}

type cache[T any] struct {
	adapter adapter
}

func NewCache[T any](store Store) Cache[T] {
	return &cache[T]{
		adapter: store.GetInstance().getAdapter(),
	}
}

func (c *cache[T]) SetJSON(key string, value *T, expiration time.Duration) error {
	return c.adapter.SetJSON(nil, key, value, expiration)
}

func (c *cache[T]) GetJSON(key string) (*T, error) {
	var dest T
	if err := c.adapter.GetJSON(nil, key, &dest); err != nil {
		return nil, err
	}
	return &dest, nil
}

func (c *cache[T]) SetJSONList(key string, values []*T, expiration time.Duration) error {
	var list []json.RawMessage
	for _, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		list = append(list, data)
	}

	return c.adapter.SetJSON(nil, key, list, expiration)
}

func (c *cache[T]) GetJSONList(key string) ([]*T, error) {
	var list []json.RawMessage
	if err := c.adapter.GetJSON(nil, key, &list); err != nil {
		return nil, err
	}

	dest := make([]*T, len(list))
	for i, data := range list {
		if err := json.Unmarshal(data, &dest[i]); err != nil {
			return nil, err
		}
	}

	return dest, nil
}
