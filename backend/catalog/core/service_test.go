package core

import (
	"context"
	"testing"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type reservationStore struct {
	Store
	keys []string
}

func (s *reservationStore) Reserve(_ context.Context, order string, items []Item, key string) (Reservation, error) {
	s.keys = append(s.keys, key)
	return Reservation{order, "reserved"}, nil
}

func TestReservationInputCanonicalization(t *testing.T) {
	s := &reservationStore{}
	svc := NewService(s)
	order, a, b := value.ID(), value.ID(), value.ID()
	items := []Item{{a, 1}, {b, 2}}
	if _, err := svc.Reserve(context.Background(), order, items); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Reserve(context.Background(), order, []Item{{b, 2}, {a, 1}}); err != nil {
		t.Fatal(err)
	}
	if s.keys[0] != s.keys[1] {
		t.Fatal("line order changed reservation identity")
	}
	if items[0].ProductID != a {
		t.Fatal("mutated caller slice")
	}
	if _, err := svc.Reserve(context.Background(), order, []Item{{a, 1}, {a, 2}}); fault.Code(err) != "invalid_argument" || len(s.keys) != 2 {
		t.Fatal("duplicate product accepted", err)
	}
}

func TestReservationTerminalStatesCannotBeReversed(t *testing.T) {
	for _, v := range []struct {
		from, to string
		ok       bool
	}{{"reserved", "confirmed", true}, {"reserved", "released", true}, {"confirmed", "confirmed", true}, {"released", "released", true}, {"confirmed", "released", false}, {"released", "confirmed", false}, {"rejected", "confirmed", false}} {
		err := CanFinalize(v.from, v.to)
		if (err == nil) != v.ok {
			t.Fatalf("%s -> %s: %v", v.from, v.to, err)
		}
	}
}
