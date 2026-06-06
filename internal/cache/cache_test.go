package cache

import (
	"testing"
	"time"
)

func TestCreateCache(t *testing.T) {
	cache := NewCache(time.Minute)

	if cache.cache == nil {
		t.Errorf("cache is nil")
	}
}

func TestAddGetCache(t *testing.T) {
	cases := []struct{
		key string
		val string
	} {
		{
			key: "key1",
			val: "val1",
		},
		{
			key: "key2",
			val: "val2",
		},
	}

	cache := NewCache(time.Minute)

	for _, c := range cases {
		cache.Add(c.key, []byte(c.val))

		actual, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("%s not found", c.key)
		}

		if string(actual) != c.val {
			t.Errorf("actual %s value not match %s expected", actual, c.val)
		}
	} 
}

func TestReapCache(t *testing.T) {
	key := "key1"
	val := "val1"

	interval := time.Millisecond * 10
	cache := NewCache(interval)

	cache.Add(key, []byte(val))
	time.Sleep(interval + time.Millisecond)

	_, ok := cache.Get(key)
	
	if ok {
		t.Errorf("%s key should have been removed", key)
	} 
}

func TestReapCacheFail(t *testing.T) {
	key := "key1"
	val := "val1"

	interval := time.Millisecond * 10
	cache := NewCache(interval)

	cache.Add(key, []byte(val))
	time.Sleep(interval / 2)

	_, ok := cache.Get(key)
	
	if !ok {
		t.Errorf("%s key should not be removed", key)
	} 
} 