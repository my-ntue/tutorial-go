# Golang Refactoring Workshop

本專案是一套專為 Golang 設計的重構實作工作坊（Refactoring Workshop），適合用於 SOLID、Idiomatic Go、Design Patterns、TDD 以及 Software Architecture 的演講與培訓。

這不是從零開發功能的 Coding Lab，也不是簡單的教科書程式片段，而是**接近真實 Backend 專案的 Mini Projects**。

## 專案核心理念

學生拿到的初始程式碼（Initial Codebase）具備以下特點：
- **可正常編譯 (Compile)**
- **可直接執行 (Run)**
- **測試全部通過 (Tests Pass)**
- **核心業務功能運作正確 (Feature Works)**

但是，**程式碼的設計品質、可維護性、可測試性與可擴充性存在嚴重缺陷（Design Smells / Anti-patterns）**。

學生的任務不是尋找 Bug，而是：
1. **閱讀與理解既有代碼**
2. **面對新的需求變更 (Requirement Change)**
3. **感受設計壓力與痛點**
4. **識別 Code Smells**
5. **進行重構並套用設計原則/模式**
6. **透過測試驗證行為一致性**

---

## 專案結構

本專案包含以下三個精細設計的 Lab：

- **`lab01-order/`**: 訂單處理服務（Order Processing Service）
  - **核心學習**: SOLID 原則（SRP, OCP, ISP, DIP）、小介面定義、依賴注入、Go 風味命名與錯誤處理。
- **`lab02-notification/`**: 多管道通知服務（Multi-channel Notification Service）
  - **核心學習**: 轉接器模式（Adapter）、策略模式（Strategy）、裝飾者模式（Decorator / Middleware）、Functional Options 模式。
- **`lab03-payment/`**: 金流處理 API（Payment Processing API）
  - **核心學習**: 規格導向開發（Spec）、TDD 實踐、測試驅動的架構上演進與橫切關注點（Cross-cutting concerns）分離。
- **`instructor/`**: 講師專屬資源
  - `teaching-guide.md`: 完整教學指南、關鍵提問、模式對應表與 Idiomatic Go 的深度討論。
  - `lab01-solution/`、`lab02-solution/`、`lab03-solution/`: 包含 `before` (初始狀態) 與 `after` (演進後的最佳實踐程式碼)。

---

## 執行與測試

專案使用 Go Modules 進行管理，不依賴任何外部資料庫、Docker 容器或網路 API Key。

您可以直接在根目錄執行所有測試：
```bash
# 格式化代碼
gofmt -w .

# 靜態檢查
go vet ./...

# 執行所有 Lab 的測試
go test -v ./...
```
