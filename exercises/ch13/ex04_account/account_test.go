package account

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// withTimeout выполняет f и проваливает тест, если она не уложилась в d.
func withTimeout(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s: не завершилось за %v (дедлок?)", what, d)
	}
}

func TestSequential(t *testing.T) {
	acc := NewAccount(100)
	defer acc.Close()
	withTimeout(t, 2*time.Second, "последовательные операции", func() {
		if got := acc.Balance(); got != 100 {
			t.Errorf("начальный баланс = %d, ожидалось 100", got)
		}
		acc.Deposit(50)
		if got := acc.Balance(); got != 150 {
			t.Errorf("после Deposit(50) баланс = %d, ожидалось 150", got)
		}
		if ok := acc.Withdraw(500); ok {
			t.Error("Withdraw(500) при балансе 150 вернул true, ожидалось false")
		}
		if got := acc.Balance(); got != 150 {
			t.Errorf("после неудачного Withdraw баланс = %d, ожидалось 150", got)
		}
		if ok := acc.Withdraw(150); !ok {
			t.Error("Withdraw(150) при балансе 150 вернул false, ожидалось true")
		}
		if got := acc.Balance(); got != 0 {
			t.Errorf("после Withdraw(150) баланс = %d, ожидалось 0", got)
		}
	})
}

func TestConcurrentDeposits(t *testing.T) {
	acc := NewAccount(0)
	defer acc.Close()
	withTimeout(t, 5*time.Second, "конкурентные пополнения", func() {
		var wg sync.WaitGroup
		for range 100 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 10 {
					acc.Deposit(1)
				}
			}()
		}
		wg.Wait()
	})
	if got := acc.Balance(); got != 1000 {
		t.Errorf("после 100×10 пополнений на 1 баланс = %d, ожидалось 1000", got)
	}
}

func TestConcurrentWithdrawals(t *testing.T) {
	acc := NewAccount(500)
	defer acc.Close()
	var success atomic.Int32
	withTimeout(t, 5*time.Second, "конкурентные списания", func() {
		var wg sync.WaitGroup
		for range 100 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if acc.Withdraw(10) {
					success.Add(1)
				}
			}()
		}
		wg.Wait()
	})
	if got := success.Load(); got != 50 {
		t.Errorf("успешных списаний по 10 со счёта 500: %d, ожидалось ровно 50", got)
	}
	if got := acc.Balance(); got != 0 {
		t.Errorf("итоговый баланс = %d, ожидалось 0", got)
	}
}

func TestCloseStopsGoroutine(t *testing.T) {
	before := runtime.NumGoroutine()
	accs := make([]*Account, 20)
	for i := range accs {
		accs[i] = NewAccount(i)
	}
	if runtime.NumGoroutine() < before+20 {
		t.Fatalf("после создания 20 счетов горутин стало %d (было %d) — у каждого счёта должна быть своя горутина-владелец",
			runtime.NumGoroutine(), before)
	}
	withTimeout(t, 2*time.Second, "Close", func() {
		for _, a := range accs {
			a.Close()
		}
	})
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("после Close горутин %d, было %d — горутины-владельцы не завершились (утечка)", n, before)
	}
}
