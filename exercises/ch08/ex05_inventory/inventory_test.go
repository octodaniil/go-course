package inventory

import (
	"errors"
	"slices"
	"testing"
)

func sample(t *testing.T) *Inventory {
	t.Helper()
	inv := NewInventory()
	if inv == nil {
		t.Fatal("NewInventory() вернул nil")
	}
	for _, it := range []Item{
		{"молоко", 8900, 10},
		{"хлеб", 4500, 3},
		{"сыр", 65000, 2},
	} {
		if err := inv.Add(it.Name, it.Price, it.Qty); err != nil {
			t.Fatalf("Add(%q, %d, %d) = %v, ожидалось nil", it.Name, it.Price, it.Qty, err)
		}
	}
	return inv
}

func TestAddAndQuantity(t *testing.T) {
	inv := sample(t)
	if q := inv.Quantity("молоко"); q != 10 {
		t.Errorf("Quantity(молоко) = %d, ожидалось 10", q)
	}
	if q := inv.Quantity("нет такого"); q != 0 {
		t.Errorf("Quantity(нет такого) = %d, ожидалось 0", q)
	}
	if err := inv.Add("молоко", 8900, 5); err != nil {
		t.Fatalf("повторный Add молока = %v, ожидалось nil", err)
	}
	if q := inv.Quantity("молоко"); q != 15 {
		t.Errorf("после повторного Add Quantity(молоко) = %d, ожидалось 15", q)
	}
}

func TestAddErrors(t *testing.T) {
	tests := []struct {
		name    string
		item    string
		price   int64
		qty     int
		wantErr error
	}{
		{"пустое название", "", 100, 1, ErrEmptyName},
		{"нулевое количество", "чай", 100, 0, ErrInvalid},
		{"отрицательное количество", "чай", 100, -3, ErrInvalid},
		{"отрицательная цена", "чай", -1, 1, ErrInvalid},
		{"другая цена", "хлеб", 5000, 1, ErrPriceMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := sample(t)
			before := inv.TotalValue()
			if err := inv.Add(tt.item, tt.price, tt.qty); !errors.Is(err, tt.wantErr) {
				t.Errorf("Add(%q, %d, %d): ошибка = %v, ожидалась %v", tt.item, tt.price, tt.qty, err, tt.wantErr)
			}
			if after := inv.TotalValue(); after != before {
				t.Errorf("неудачный Add изменил склад: стоимость %d → %d", before, after)
			}
		})
	}
	t.Run("бесплатный товар допустим", func(t *testing.T) {
		inv := sample(t)
		if err := inv.Add("пакет", 0, 100); err != nil {
			t.Errorf("Add(пакет, 0, 100) = %v, ожидалось nil", err)
		}
	})
}

func TestRemove(t *testing.T) {
	inv := sample(t)
	if err := inv.Remove("молоко", 4); err != nil {
		t.Fatalf("Remove(молоко, 4) = %v", err)
	}
	if q := inv.Quantity("молоко"); q != 6 {
		t.Errorf("Quantity(молоко) = %d, ожидалось 6", q)
	}

	errCases := []struct {
		item    string
		qty     int
		wantErr error
	}{
		{"чай", 1, ErrNotFound},
		{"хлеб", 4, ErrNotEnough},
		{"хлеб", 0, ErrInvalid},
		{"хлеб", -1, ErrInvalid},
	}
	for _, tt := range errCases {
		if err := inv.Remove(tt.item, tt.qty); !errors.Is(err, tt.wantErr) {
			t.Errorf("Remove(%q, %d): ошибка = %v, ожидалась %v", tt.item, tt.qty, err, tt.wantErr)
		}
	}
	if q := inv.Quantity("хлеб"); q != 3 {
		t.Errorf("после неудачных Remove Quantity(хлеб) = %d, ожидалось 3", q)
	}

	// Удаление до нуля убирает товар совсем.
	if err := inv.Remove("сыр", 2); err != nil {
		t.Fatalf("Remove(сыр, 2) = %v", err)
	}
	for _, it := range inv.Items() {
		if it.Name == "сыр" {
			t.Error("товар с нулевым количеством должен быть удалён со склада")
		}
	}
	if err := inv.Remove("сыр", 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Remove(сыр, 1) после удаления: ошибка = %v, ожидалась ErrNotFound", err)
	}
	// После удаления товар можно снова добавить с другой ценой.
	if err := inv.Add("сыр", 70000, 1); err != nil {
		t.Errorf("Add(сыр, 70000, 1) после полного удаления = %v, ожидалось nil", err)
	}
}

func TestTotalValue(t *testing.T) {
	inv := sample(t)
	want := int64(8900*10 + 4500*3 + 65000*2)
	if got := inv.TotalValue(); got != want {
		t.Errorf("TotalValue() = %d, ожидалось %d", got, want)
	}
	_ = inv.Remove("молоко", 4)
	want = 8900*6 + 4500*3 + 65000*2
	if got := inv.TotalValue(); got != want {
		t.Errorf("после Remove TotalValue() = %d, ожидалось %d", got, want)
	}
	if got := NewInventory().TotalValue(); got != 0 {
		t.Errorf("TotalValue() пустого склада = %d, ожидалось 0", got)
	}
}

func TestItems(t *testing.T) {
	inv := sample(t)
	want := []Item{
		{"молоко", 8900, 10},
		{"сыр", 65000, 2},
		{"хлеб", 4500, 3},
	}
	got := inv.Items()
	if !slices.Equal(got, want) {
		t.Fatalf("Items() = %+v, ожидалось %+v", got, want)
	}
	got[0].Qty = 1000
	got[0].Price = 1
	if q := inv.Quantity("молоко"); q != 10 {
		t.Errorf("изменение результата Items() изменило склад: Quantity(молоко) = %d", q)
	}
	if v := inv.TotalValue(); v != 8900*10+4500*3+65000*2 {
		t.Errorf("изменение результата Items() изменило стоимость склада: %d", v)
	}
}

func TestLowStock(t *testing.T) {
	inv := sample(t)
	tests := []struct {
		threshold int
		want      []string
	}{
		{1, nil},
		{3, []string{"сыр"}},
		{4, []string{"сыр", "хлеб"}},
		{100, []string{"молоко", "сыр", "хлеб"}},
	}
	for _, tt := range tests {
		got := inv.LowStock(tt.threshold)
		if !slices.Equal(got, tt.want) && !(len(got) == 0 && len(tt.want) == 0) {
			t.Errorf("LowStock(%d) = %v, ожидалось %v", tt.threshold, got, tt.want)
		}
	}
}
