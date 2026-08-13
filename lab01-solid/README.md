# Lab 1: SOLID Principles & Idiomatic Go

## Student Mission

目前 Order Service 功能正常，可以計算金額、儲存訂單、發送通知並印出 Log。

但是團隊在維護過程中發現以下痛點：
1. **新增折扣規則越來越困難**：每次有新的客群折扣（例如：學生、VIP 等），都必須深入修改 `OrderService` 的核心邏輯。
2. **OrderService 越來越大**：它做的事情太多了，從驗證、計算金額、折扣、資料持久化、發送通知到日誌記錄，全都混在一起。
3. **Repository 很難測試**：`OrderRepository` 介面包含了大量的方法（Create、Update、Delete、Find、FindAll、Export、Count），但在目前的 Order 流程中，我們其實只使用了其中少數幾個方法。如果要寫 Unit Test 去 Mock 它是件極度痛苦的事。
4. **依賴關係不夠清晰**：OrderService 內部直接用 `NewMemoryRepository()` 寫死了具體實作，無法在測試時抽換成 Mock。
5. **程式命名帶有濃厚的 Java 風味**：出現了 `IOrderRepository`, `OrderRepositoryImpl`, `IOrderService`, `OrderServiceImpl` 等命名，並且有大量不必要的 Getter/Setter 與過度設計的建構子。

請在**不改變既有行為 (Behavior)** 的前提下進行重構。重構完成後，所有的測試必須仍然通過！

## 執行與測試方式

在當前目錄下執行：

```bash
# 執行所有測試，確保行為未改變
go test -v ./...

# 執行 CLI Demo 觀察輸出
go run main.go
```
