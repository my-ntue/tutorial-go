# Lab 1: Order Processing Service (SOLID & Idiomatic Go)

## 學生任務說明 (Student Mission)

我們目前有一個運作正常的 Ecommerce 訂單處理系統，包含計算金額、折扣、運費、儲存訂單、發送通知並寫入稽核日誌等功能。

### 團隊面臨的痛點與設計壓力

1. **新業務需求變更**：
   - 產品經理提出：需要新增一個 **Premium Customer (`premium`)** 的折扣級別，該級別享有 **15% 折扣**。
   - 此外，為了促銷，**VIP 客戶的訂單小計金額 (Subtotal) 達到 5000 元（含）以上時，能獲得額外 5% 折扣（即總折扣率為 10% + 5% = 15%）**。
   - 產品研發主管告知：未來 Customer Type 與其折扣規則將會持續且頻繁地增加。
2. **底層儲存技術換代**：
   - 目前 OrderService 直接寫死並自行實作了記憶體儲存 `MemoryOrderRepository`。
   - 為了支援高流量，未來會將儲存層抽換成 PostgreSQL 資料庫。我們需要讓 OrderService 與底層具體 DB 儲存技術解耦。
3. **介面肥大與測試困難**：
   - 當前的 `IOrderRepository` 定義了許多方法（Create, Update, Delete, FindByID, Count, Export 等），但在目前的訂單建立核心業務流程中，其實只用到了其中的一小部分。這導致我們在為 `OrderService` 撰寫測試時，若要 Mock 這個 Repository，會需要實作很多根本用不到的空方法。

### 你的挑戰

在**不改變既有業務行為、且確保所有測試皆能通過 (Green)** 的前提下：
1. 為 Premium 客戶與 VIP 加碼折扣實作新的需求。
2. 重構程式架構，消除核心服務的設計腐化，使其符合 SOLID 與 Idiomatic Go 原則。

*提示：請思考誰才是 Interface 的擁有者？如何利用組合（Composition）來分拆職責？不要依賴傳統的 Java 式設計結構。*

## 執行與測試方式

在 `lab01-order/` 目錄下執行：

```bash
# 執行測試
go test -v ./...

# 執行 Demo
go run cmd/demo/main.go
```
