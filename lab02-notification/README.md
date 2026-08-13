# Lab 2: Multi-channel Notification Service (Design Patterns & Composition)

## 學生任務說明 (Student Mission)

本專案是一個支援多個管道的系統通知發送服務（支援 Email、LINE 與 Discord）。

目前，所有的通知管道發送邏輯都耦合在單一個結構體 `NotificationService` 的 `Send` 方法中。

### 團隊面臨的痛點與設計壓力

1. **產品經理提出新需求 (Requirement Change)**:
   - **新增管道**：系統需要支援 **Slack 通知**。
   - **客製化 Retry 次數**：
     - Email 需要在失敗時進行 **2 次** Retry。
     - LINE 需要進行 **3 次** Retry。
     - Slack 需要進行 **5 次** Retry。
     - **Discord 不需要任何自動 Retry 運作**。
   - **日誌與監控指標**：所有管道都需要寫入 Logging 並收集 Metrics。
   - **稽核日誌 (Audit Logging)**：**只有 Email 與 Slack 發送時需要記錄稽核日誌 (Audit Log)**，其餘管道不需要。
2. **硬編碼與程式碼膨脹**：
   - 目前每次有新的通知通道，我們都需要在巨大的 `switch` 語句中撰寫大量的重複代碼：包括引導驗證、初始化 SDK 呼叫、錯誤 Retry、監控與日誌收集等。
   - 不同的第三方 SDK (EmailSDK, LineClient, DiscordWebhook) 原本的 API 格式與參數非常不一致。我們將所有轉換邏輯都塞在 switch case 裡，導致程式碼臃腫且難以撰寫單體測試。

### 你的挑戰

請在**不改變既有發送行為、不讓 `NotificationService.Send()` 程式碼繼續膨脹、且確保所有測試皆能通過 (Green)** 的前提下：
1. 實作 Slack 管道，並滿足各管道特有的 Retry、Metrics、Logging 與 Audit Logging 組合規則。
2. 重構程式架構，讓新增管道不需要去修改核心 `Send` 的骨幹流程。

*提示：請思考如何轉換不同的 API 簽名？如何使用 Decorator（裝飾者模式）與 Composition（組合）將 Retry、Logging、Metrics 這些切面（Cross-cutting concerns）邏輯與核心發送邏輯徹底抽離？*

## 執行與測試方式

在 `lab02-notification/` 目錄下執行：

```bash
# 執行測試
go test -v ./...

# 執行 Demo
go run cmd/demo/main.go
```
