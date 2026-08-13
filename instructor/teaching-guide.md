# Golang Refactoring Workshop: Instructor's Teaching Guide

本指南為 Golang SOLID / Idiomatic Go / Design Patterns / TDD 課程之講師手冊，針對課程內的三個 Refactoring Labs 提供引導策略、關鍵提問、架構演進歷程與深度探討。

---

## 研討課程大綱與難度演進

| Lab 名稱 | 預計時間 | 學習目標 (Learning Objectives) | 刻意設計的 Code Smells |
| :--- | :--- | :--- | :--- |
| **Lab 1: Order Processing** | 20-30m | SOLID 原則 (SRP/OCP/ISP/DIP)、Go 小介面哲學、消弭 Java 式命名、精簡結構。 | God Service, 依賴具體 (DIP violation), switch-case 折扣計算 (OCP violation), 臃腫介面。 |
| **Lab 2: Notification** | 25-35m | 轉接器模式 (Adapter)、策略模式 (Strategy)、裝飾者鏈 (Decorator)、Functional Options。 | Switch 處理各大 SDK, 相同切面程式碼重複拷貝 (Retry/Metrics/Logging/Audit)。 |
| **Lab 3: Payment API** | 30-40m | Spec 導向開發、TDD 實戰、演進式設計 (Make it work -> Refactor)、綜合橫切關注點抽離。 | 扁平式 SDK 與金額檢查硬編碼於 Controller, 混合業務與基礎設施細節。 |

---

## LAB 1 — 觀念引導與課堂提問

### 1. 課前基礎 (Before Class)
學生應已理解 SOLID 的字面定義，以及 Go Interface 的隱式滿足（Structural typing）特性。

### 2. 課堂觀察與引導 (First Observation)
給學生 3 分鐘閱讀 `lab01-order` 代碼，特別引導他們思考：
* 如果現在要新增 `premium` 折扣規則與 VIP 加碼，必須改動 `OrderService` 的哪裡？
* 儲存層從 `MemoryOrderRepository` 轉為 PostgreSQL 時，為什麼 `order/service.go` 需要重新編譯甚至重寫？

### 3. 講師關鍵提問 (Questions to Ask)
- ❓ **「如果這個系統的折扣與 DB 永不變更，重構它的經濟價值在哪裡？」**
  *（引導：沒有變更痛點就沒有重構的必要，避免過度工程 (Over-engineering)。）*
- ❓ **「`IOrderRepository` 介面包含了 `Export` 與 `Count`，但 Service 沒用。這個介面是為誰設計的？」**
  *（引導：介面不是底層資料庫的宣示，而是**消費者 (Consumer) 宣告它所需要的行為**。在 Go 中介面應放在 Consumer 包。）*
- ❓ **「我們真的需要 `GetID()` / `SetID()` 這種 Getter/Setter 嗎？」**
  *（引導：Go 傾向使用單純的 Exported Fields (e.g. `ID`) 表達 DTO 與純資料載體，不需要為了寫 Getter 而寫。）*

---

## LAB 2 — 觀念引導與課堂提問

### 1. 課前基礎 (Before Class)
理解裝飾者模式 (Decorator) 如何藉由實現相同的介面來做功能包裹（類似 HTTP Middleware 概念）。

### 2. 講師關鍵提問 (Questions to Ask)
- ❓ **「當我們需要新增 Slack 通知，並且要求 Slack 有 5 次 Retry，我們要修改 `Send()` 的哪幾個 switch？」**
  *（引導：會發現要修改 validation、retry、metrics、logging 多個地方，這是嚴重的 design pressure。）*
- ❓ **「我們需要為 Sender 定義 `interface` 還是 `type Sender func(...)` 比較好？」**
  *（引導：如果介面只有單一方法，在 Go 中以 `type SenderFunc func(...)` 來實作更能發揮函數是一等公民的靈活性。）*
- ❓ **「什麼時候該用 Functional Options 模式，什麼時候用建構子參數就好？」**
  *（引導：當可選參數超過 3 個，且大部分有默認值時，Functional Options 能提供優雅的調用 API；少數參數則普通建構子更直接。）*

---

## LAB 3 — 觀念引導與課堂提問

### 1. TDD 演進示範 (Git-style Evolution)
本 Lab 難度最高，不要讓學生一開始就寫出完美的 Decorator 鏈。建議按照以下步驟引導演進：
1. **Step 1 (Make it work)**: 學生直接在 `CreatePayment` 的 switch 中加入 `case "line_pay"`，並在最前端塞入 `amount` 上限檢查。
2. **Step 2 (Observe pain)**: 雖然測試綠燈，但此時核心邏輯已被混雜的 validation、各 SDK 的 API 調用與 retry 機制嚴重弄髒。
3. **Step 3 (Refactor - Adapter)**: 抽取 `PaymentMethod` 介面，為 CC, Bank, LinePay 撰寫 Adapter。
4. **Step 4 (Refactor - Decorator)**: 將 Retry、Audit Log、Metrics 從 Adapter 中剝離，宣告為通用的 Decorator 包裹對象。

---

## Idiomatic Go 對照表 (OO Style vs Idiomatic Go)

### 1. Strategy (策略模式)
- **OO Style**:
  ```go
  type DiscountStrategy interface {
      Calculate(amount int) int
  }
  ```
- **Idiomatic Go**:
  ```go
  type DiscountFunc func(int) int
  ```
  *討論：當策略只有一個核心算法且無狀態時，Function Type 更直覺、更好宣告與 Mock。*

### 2. Builder (建造者模式) vs Functional Options
- **OO Style**:
  ```go
  ServerBuilder.SetPort(80).SetLogger(l).Build()
  ```
- **Idiomatic Go (Functional Options)**:
  ```go
  NewServer(WithPort(80), WithLogger(l))
  ```

### 3. Command (命令模式)
- **OO Style**:
  ```go
  type Command interface { Execute() error }
  ```
- **Idiomatic Go**:
  ```go
  type Command func() error
  ```

### 4. Singleton (單例模式)
- **非推薦**: 全域全裸的全域變數。
- **Idiomatic Go**: 藉由 `sync.Once` 延遲初始化，或是透過建構子顯示注入依賴物件（Explicit dependency injection），大幅提升可測試性。
