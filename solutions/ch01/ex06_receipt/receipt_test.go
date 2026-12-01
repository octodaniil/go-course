package receipt

import "testing"

func TestReceipt(t *testing.T) {
	const head = "Товар       | Кол|    Сумма\n" +
		"------------+----+---------\n"
	const sep = "------------+----+---------\n"

	tests := []struct {
		name  string
		items []Item
		want  string
	}{
		{
			name: "пустой чек",
			want: head + sep + "ИТОГО       |   0|     0.00\n",
		},
		{
			name:  "одна позиция",
			items: []Item{{Name: "Хлеб", Qty: 2, Price: 45.5}},
			want: head +
				"Хлеб        |   2|    91.00\n" +
				sep +
				"ИТОГО       |   2|    91.00\n",
		},
		{
			name: "несколько позиций",
			items: []Item{
				{Name: "Хлеб", Qty: 2, Price: 45.5},
				{Name: "Молоко ультрапастеризованное", Qty: 1, Price: 89.9},
				{Name: "Сыр", Qty: 3, Price: 333.33},
			},
			want: head +
				"Хлеб        |   2|    91.00\n" +
				"Молоко ультр|   1|    89.90\n" +
				"Сыр         |   3|   999.99\n" +
				sep +
				"ИТОГО       |   6|  1180.89\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Receipt(tt.items)
			if got != tt.want {
				t.Errorf("Receipt(%v) =\n%s\nожидалось\n%s", tt.items, got, tt.want)
			}
		})
	}
}
