package wallet

import (
	"myproject/finance-tracker/finance"
	"testing"
	"time"
)

type FakeStorage struct {
	transactions []finance.Transaction
}

func (f *FakeStorage) Save(transaction []finance.Transaction) error {
	return nil
}
func (f *FakeStorage) Load() ([]finance.Transaction, error) {
	return nil, nil
}

type BalanceTestCase struct {
	Name         string
	Transactions []finance.Transaction
	WantAmount   float64
}

func TestGetBalance(t *testing.T) {

	income, err := finance.NewTransaction(1, 1000, "Доход", finance.TypeIncome,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}
	expense, err := finance.NewTransaction(2, 300, "Расход", finance.TypeExpense,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}

	income1, err := finance.NewTransaction(3, 500, "Доход", finance.TypeIncome,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}
	expense1, err := finance.NewTransaction(2, 500, "Расход", finance.TypeExpense,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}

	income2, err := finance.NewTransaction(3, 200, "Доход", finance.TypeIncome,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}
	expense2, err := finance.NewTransaction(2, 500, "Расход", finance.TypeExpense,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}

	balanceTestCase := []BalanceTestCase{
		{"Пустой кошелёк", nil, 0},
		{"Доход на 1000", []finance.Transaction{*income}, 1000},
		{"Расход на 300", []finance.Transaction{*expense}, -300},
		{"Доход расход", []finance.Transaction{*income, *expense}, 700},
		{"Равные доход, расход", []finance.Transaction{*income1, *expense1}, 0},
		{"Расход превышает доход", []finance.Transaction{*income2, *expense2}, -300},
	}

	for _, test := range balanceTestCase {

		t.Run(test.Name, func(t *testing.T) {
			fakeStorage := FakeStorage{}
			w, err := NewWallet(&fakeStorage)
			if err != nil {
				t.Fatalf("Ошибка создания кошелька %v ", err)
			}

			for _, transaction := range test.Transactions {
				err = w.AddTransaction(transaction)
				if err != nil {
					t.Fatalf("Ошибка добавления транзакции %v ", err)
				}

			}

			got := w.GetBalance()
			if got != test.WantAmount {
				t.Errorf("%s: ожидали %v, получили %v", test.Name, test.WantAmount, got)
			}
		})

	}

}

type AddTransactionTestCase struct {
	Name         string
	Transactions []finance.Transaction
	WantCount    int
	WantErr      bool
}

func TestAddTransaction(t *testing.T) {

	income, err := finance.NewTransaction(1, 1000, "Зарпоата", finance.TypeIncome,
		time.Now(), "Тестовая проверка")

	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}
	expense, err := finance.NewTransaction(2, 300, "Продукты", finance.TypeExpense,
		time.Now(), "Тестовая проверка")
	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}

	duplicate, err := finance.NewTransaction(1, 300, "Премия", finance.TypeIncome,
		time.Now(), "Тестовая проверка")
	if err != nil {
		t.Fatalf("Транзакция не создана %v ", err)
	}

	addTransactionTestCase := []AddTransactionTestCase{

		{"Добавление одной транзакции", []finance.Transaction{*income}, 1, false},
		{"Добавление двух транзакций", []finance.Transaction{*income, *expense}, 2, false},
		{"Добавление дубликата", []finance.Transaction{*income, *duplicate}, 1, true},
	}

	for _, test := range addTransactionTestCase {
		t.Run(test.Name, func(t *testing.T) {
			fakeStorage := FakeStorage{}
			w, err := NewWallet(&fakeStorage)
			if err != nil {
				t.Fatalf("Ошибка создания кошелька %v ", err)
			}

			for _, transaction := range test.Transactions {
				err = w.AddTransaction(transaction)
				if err != nil {
					break
				}

			}
			getCount := len(w.GetTransactions())
			if getCount != test.WantCount {
				t.Errorf("Ожидали: %d, получили: %d", test.WantCount, getCount)
			}
			gotErr := err != nil
			if gotErr != test.WantErr {
				t.Errorf("Ожидали: %t, получили: %t", test.WantErr, gotErr)
			}

		})
	}
}
