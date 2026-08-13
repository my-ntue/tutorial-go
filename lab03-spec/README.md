# Lab 3: Spec-driven Development, TDD & Architecture

## Student Mission

我們目前擁有一個基本的 Payment API / Payment Service。

它支援兩種付款管道：
1. **Credit Card (`credit_card`)**
2. **Bank Transfer (`bank_transfer`)**

目前的 API 規格 (Spec) 定義如下：

```yaml
version: v1
endpoint:
  name: CreatePayment
request:
  amount: int       # 金額
  method: string    # 付款方式 ("credit_card" 或 "bank_transfer")
response:
  payment_id: string
  status: string
```

### 突然收到新的需求與 Spec 變更 (Requirement Change)

1. **新增管道**：需要支援 **LINE Pay (`line_pay`)**。
2. **商業邏輯驗證**：
   - 金額 `amount` 必須大於 `0`。
   - 不同的付款方式有不同的上限額度限制：
     - **LINE Pay (`line_pay`)**：最高額度為 `100,000` (10萬)。
     - **Bank Transfer (`bank_transfer`)**：最高額度為 `500,000` (50萬)。
     - **Credit Card (`credit_card`)**：無最高額度限制。
3. **未來擴充性**：團隊預期未來會引入更多 Payment Provider，因此希望能有合理的架構設計來承接，而非在 `CreatePayment` 函式中寫一堆 `if-else` 或 `switch`。

### 你的任務 (Your Mission)

請遵循 **TDD (Test-Driven Development)** 流程來實作此變更：
1. **不要直接修改 Production Code！**
2. 請先打開 `main_test.go`，將上述的新需求（LINE Pay 支援、額度上限規則、金額大於 0 驗證）寫成測試案例。此時執行 `go test ./...` 應該會**失敗**。
3. 接著，逐步修改 `main.go` 中的實作，使其通過測試。
4. **重構**：現有程式架構直接在 `CreatePayment` 裡面寫死邏輯。請重構它，使其符合開放封閉原則 (OCP)，讓未來新增 Payment Provider 時，不需要修改 `CreatePayment` 的核心調度邏輯。

### 終極挑戰 (Final Challenge)

重構完後，團隊又提出一項橫切關注點 (Cross-cutting concern) 的需求：
- 所有 Payment 都需要 **Audit Logging**（記錄付款建立資訊）。
- **LINE Pay** 需要支援 **Retry** 邏輯。
- **Credit Card** 需要支援 **Metrics 收集**。

請思考：你能否運用 Lab 2 學到的 **Decorator**、**Middleware** 或 **Composition** 來優雅地完成這些橫切關注點，而不破壞原本乾淨的 Payment 邏輯？

## 執行與測試方式

在當前目錄下執行：

```bash
# 執行所有測試
go test -v ./...
```
