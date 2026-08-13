# Lab 3: Payment Processing API (Spec & TDD & Architecture Evolution)

## 學生任務說明 (Student Mission)

本專案是一個簡化的金流處理服務，目前支援信用卡付款與銀行轉帳。

你的主管希望整個團隊在實作此功能變更時，嚴格遵循 **TDD (Test-Driven Development) 與規格導向設計 (Spec-driven Development)** 的開發工作流：
1. **閱讀 `spec/payment-v2.yaml` 規格說明**。
2. **在實作任何程式之前，先在 `payment_test.go` 中新增/修改會失敗的測試案例（Red 燈狀態）**。
3. **執行 `go test ./...` 驗證測試是否如預期失敗**。
4. **修改代碼以通過測試（Green 燈狀態）**。
5. **對架構進行優雅的重構（Refactor），以滿足高內聚與低耦合設計，並保證測試繼續通過**。

---

## 需求與 Spec 變更說明

我們收到了新的 API 設計規範 `spec/payment-v2.yaml`，需要配合調整金流系統。

### 1. 新增金流管道
- 系統需要支援 **LINE Pay (`line_pay`)** 作為付款管道。
- LINE Pay 金流服務商使用的 SDK 如下：
  ```go
  type LinePayClient struct{}

  func (l *LinePayClient) Request(amount int, currency string, orderID string) (transactionID string, returnCode string, err error)
  ```

### 2. 金額與上限驗證規則
- 所有管道的付款金額 `amount` 必須大於 `0`。
- 不同的付款方式有不同的上限額度限制：
  - **Credit Card (`credit_card`)**：上限為 `200,000` (20萬)。
  - **Bank Transfer (`bank_transfer`)**：上限為 `500,000` (50萬)。
  - **LINE Pay (`line_pay`)**：上限為 `100,000` (10萬)。

### 3. 橫切關注點 (Cross-cutting Concerns)
- 所有的付款都必須寫入 **Audit Logging**（日誌記錄）與 **Metrics**（監控統計）。
- 當服務商連線暫時失敗時：
  - **`credit_card`** 與 **`line_pay`** 必須進行自動 **Retry**。
  - **`bank_transfer` 絕對不能進行任何自動 Retry**（因重複發送可能導致重覆扣款）。

---

## 設計壓力與痛點

當前 `PaymentService.CreatePayment()` 在內部使用 switch 區塊寫死了信用卡與銀行轉帳的驗證、SDK 調用與錯誤處理。

如果我們直接把 LINE Pay、金額上限檢查、Retry 機制與 Logging 程式碼堆疊進去，會造成大量的重複程式碼、邏輯分歧與高度耦合。

請依循 **TDD 流程**，先擴充你的測試套件，並在此壓力之下，優雅地演進你的金流模組架構。

## 執行與測試方式

在 `lab03-payment/` 目錄下執行：

```bash
# 執行測試
go test -v ./...
```
