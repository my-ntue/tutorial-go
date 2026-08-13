package order

import (
	"context"
	"fmt"
)

// OrderService 處理訂單建立的核心商業邏輯，符合 SOLID 設計原則。
type OrderService struct {
	writer           OrderWriter               // 透過依賴注入 (DIP) 注入儲存端介面
	notifier         Notifier                  // 透過依賴注入 (DIP) 注入通知傳送介面
	logger           AuditLogger               // 透過依賴注入 (DIP) 注入日誌寫入介面
	discountPolicies map[string]DiscountPolicy // 折扣策略清單 (解決 OCP violation switch-case)
}

func NewOrderService(
	writer OrderWriter,
	notifier Notifier,
	logger AuditLogger,
	policies map[string]DiscountPolicy,
) *OrderService {
	return &OrderService{
		writer:           writer,
		notifier:         notifier,
		logger:           logger,
		discountPolicies: policies,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	orderID string,
	customerID string,
	customerType string,
	items []OrderItem,
) (*Order, error) {

	// 1. 使用 Early Return 驗證參數，降低巢狀結構提高易讀性
	if customerID == "" {
		return nil, ErrInvalidCustomerID
	}
	if len(items) == 0 {
		return nil, ErrItemsCannotBeEmpty
	}
	for _, item := range items {
		if item.Price <= 0 {
			return nil, ErrInvalidItemPrice
		}
		if item.Quantity <= 0 {
			return nil, ErrInvalidQuantity
		}
	}

	// 2. 計算商品總額
	subtotal := 0
	for _, item := range items {
		subtotal += item.Price * item.Quantity
	}

	// 3. 套用策略模式動態計算折扣 (OCP)
	policy, ok := s.discountPolicies[customerType]
	if !ok {
		return nil, ErrUnsupportedCustomer
	}
	discount := policy.CalculateDiscount(subtotal)

	// 4. 計算運費
	shippingFee := 100
	if subtotal >= 2000 {
		shippingFee = 0
	}

	total := subtotal - discount + shippingFee
	if total < 1 {
		return nil, ErrOrderTooSmall
	}

	order := &Order{
		ID:           orderID,
		CustomerID:   customerID,
		CustomerType: customerType,
		Items:        items,
		Subtotal:     subtotal,
		Discount:     discount,
		ShippingFee:  shippingFee,
		Total:        total,
		Status:       "pending",
	}

	// 5. 儲存至資料庫。使用 Go %w wrapper 保留底層錯誤追蹤。
	err := s.writer.Save(ctx, order)
	if err != nil {
		s.logger.Log(ctx, fmt.Sprintf("儲存訂單 %s 失敗: %v", orderID, err))
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 6. 發送訂單確認通知 (失敗時僅寫入日誌，不中斷整體流程)
	err = s.notifier.SendConfirmation(ctx, orderID, total)
	if err != nil {
		s.logger.Log(ctx, fmt.Sprintf("發送通知給客戶失敗，訂單編號: %s: %v", orderID, err))
	}

	// 7. 寫入稽核日誌
	s.logger.Log(ctx, fmt.Sprintf("訂單 %s 建立成功。實付總金額: %d", orderID, total))

	return order, nil
}
