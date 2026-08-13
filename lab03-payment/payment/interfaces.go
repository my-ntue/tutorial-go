package payment

import "context"

// PaymentMethod 抽象化不同金流服務商付款的介面 (策略與轉接器模式)
type PaymentMethod interface {
	Pay(ctx context.Context, amount int, orderID string) (string, error)
}

// PaymentRecord 系統金流交易紀錄
type PaymentRecord struct {
	ID         string // 交易流水號
	CustomerID string // 客戶 ID
	Amount     int    // 金額
	Method     string // 金流管道 (例如: credit_card, bank_transfer, line_pay)
	Status     string // 最終狀態 (success, failed)
	ProviderID string // 第三方支付系統交易序號
}

// PaymentStore 紀錄儲存介面 (符合 ISP 原則)
type PaymentStore interface {
	Save(ctx context.Context, p *PaymentRecord) error
}

// AuditLogger 系統日誌記錄器介面
type AuditLogger interface {
	Log(ctx context.Context, msg string)
}

// MetricsTracker 指標追蹤收集器介面
type MetricsTracker interface {
	Increment(key string)
}
