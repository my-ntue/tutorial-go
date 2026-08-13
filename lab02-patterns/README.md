# Lab 2: Design Pattern Recognition & Go Features

## Student Mission

我們擁有一個 Notification Service，它負責處理：
1. **Email 通知**
2. **LINE 通知**
3. **Discord 通知**

目前所有通知共用 `SendNotification` 函式。但在函式內部：
1. 它用很大的 `switch` 來處理不同的通道（Email、LINE、Discord）。
2. 它將 **Logging、Retry、Metrics 還有基本 Validation** 全都直接塞在同一個 function 裡面。

### 產品經理提出的新需求 (Requirement Change)

1. **新增管道**：系統需要支援 **Slack Notification**。
2. **切面需求 (Cross-cutting concerns)**：
   - **所有**通知管道都需要 Logging。
   - **只有** external/部分特定管道（例如 LINE, Slack, Discord）需要 Retry 邏輯，而 Email 則不需要。
   - **Metrics**（監控指標）需要能在未來隨時被抽換，以便對接到 Prometheus 或其他 APM 工具。

請不要直接修改 `SendNotification` 讓它繼續膨脹！請重構此專案，使其好擴充、好維護且低耦合。

## 執行與測試方式

在當前目錄下執行：

```bash
# 執行所有測試，確保行為未改變
go test -v ./...

# 執行 CLI Demo 觀察輸出
go run main.go
```
