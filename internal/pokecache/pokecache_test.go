package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	c := NewCache(time.Second * 10)
	c.Add("Chikorita", []byte("Grass"))
	actual, ok := c.Get("Chikorita")
	if !ok {
		t.Fatalf("Entry was not created")
	}
	expected := "Grass"
	if string(actual) != expected {
		t.Errorf("Error:\nexpected: %q\n got: %q", expected, actual)
	}
}

func TestMissingEntry(t *testing.T) {
	c := NewCache(time.Second * 10)
	c.Add("Chikorita", []byte("Grass"))
	c.Add("Totodile", []byte("Water"))
	val, ok := c.Get("Cyndaquil")
	if ok {
		t.Fatalf("Error:\n Entry: %q should not exist in cache", val)
	}
	val, ok = c.Get("Chikorita")
	if !ok {
		t.Errorf("Error:\n Entry: %q should exist in cache", val)
	}
}

func TestReplace(t *testing.T) {
	c := NewCache(time.Second * 10)
	c.Add("Swampert", []byte("Ground"))
	c.Add("Swampert", []byte("Water"))
	actual, ok := c.Get("Swampert")
	if !ok {
		t.Fatalf("Error:\n Entry: %q should exist in cache", actual)
	}
	expected := "Water"
	if string(actual) != expected {
		t.Errorf("Error:\nexpected: %q\n got: %q", expected, actual)
	}
}

func TestExpiredEntry(t *testing.T) {
	c := NewCache(time.Second * 1)
	c.Add("Meganium", []byte("Grass"))
	actual, ok := c.Get("Meganium")
	if !ok {
		t.Fatalf("Error:\n Entry: %q should exist in cache", actual)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, ok := c.Get("Meganium"); !ok {
			return
		}
		if !time.Now().Before(deadline) {
			t.Fatal("Meganium was not removed within 3 seconds")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestFreshEntry(t *testing.T) {
	c := NewCache(time.Second * 1)
	c.Add("Typhlosion", []byte("Fire"))
	actual, ok := c.Get("Typhlosion")
	if !ok {
		t.Fatalf("Error:\n Entry: %q should exist in cache", actual)
	}
	expected := "Fire"
	if string(actual) != expected {
		t.Errorf("Error:\nexpected: %q\n got: %q", expected, actual)
	}
}
