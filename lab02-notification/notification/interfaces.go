package notification

import "context"

// Sender 抽象化了通知發送的介面定義 (依賴倒置原則 DIP + 轉接器模式 Adapter)。
type Sender interface {
	Send(ctx context.Context, recipient string, msg string) error
}

// SenderFunc 提供將 Go 普通函式包裹成通知 Sender 實作的能力。
type SenderFunc func(ctx context.Context, recipient string, msg string) error

func (f SenderFunc) Send(ctx context.Context, recipient string, msg string) error {
	return f(ctx, recipient, msg)
}
