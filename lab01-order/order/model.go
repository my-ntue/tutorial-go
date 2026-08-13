package order

// OrderItem 代表訂單中的商品項目。
type OrderItem struct {
	ProductID string // 商品 ID
	Name      string // 商品名稱
	Price     int    // 商品單價
	Quantity  int    // 購買數量
}

// Order 代表電子商務系統中的訂單領域模型。
// 遵循 Go 語言設計風格：直接公開欄位，以簡單直接的資料結構儲存狀態，移除無意義的 Getter/Setter 封裝。
type Order struct {
	ID           string      // 訂單編號
	CustomerID   string      // 客戶編號
	CustomerType string      // 客戶級別 (normal, vip, student, premium)
	Items        []OrderItem // 訂單商品清單
	Subtotal     int         // 小計金額
	Discount     int         // 折扣金額
	ShippingFee  int         // 運費金額
	Total        int         // 應付總金額
	Status       string      // 訂單處理狀態 (例如 pending)
}
