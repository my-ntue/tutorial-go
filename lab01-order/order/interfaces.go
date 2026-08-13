package order

import "context"

// OrderWriter 代表為訂單服務 (消費者) 定義的儲存層介面。
// 遵循介面隔離原則 (ISP)，僅宣告所需要的 Save 方法，將介面定義在消費者端 (Consumer-defined interface)。
type OrderWriter interface {
	Save(ctx context.Context, o *Order) error
}

// Notifier 代表發送通知元件的介面。
type Notifier interface {
	SendConfirmation(ctx context.Context, orderID string, total int) error
}

// AuditLogger 代表稽核日誌寫入元件的介面。
type AuditLogger interface {
	Log(ctx context.Context, msg string)
}

// DiscountPolicy 代表計算折扣金額的策略抽象 (符合 OCP 開放封閉原則)。
type DiscountPolicy interface {
	CalculateDiscount(subtotal int) int
}

// DiscountPolicyFunc 提供支援將 Go 函式直接滿足 DiscountPolicy 介面的 Functional Wrapper 機制。
type DiscountPolicyFunc func(subtotal int) int

func (f DiscountPolicyFunc) CalculateDiscount(subtotal int) int {
	return f(subtotal)
}
