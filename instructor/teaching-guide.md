# Golang Refactoring Workshop: Instructor's Teaching Guide

此教學指南專門針對 **Golang SOLID / Idiomatic Go / Design Patterns / TDD** 演講與 Refactoring 工作坊設計，詳細說明各 Lab 的 Code Smells、探討問題、預期重構方向與教學對應。

---

## 課程安排與難度設計

本工作坊採「漸進式難度」設計，每個 Lab 約佔 **10 ~ 25 分鐘** 的實作時間，適合穿插於對應的觀念講授之後：

| Lab 編號 | 課程主題 | 難度評級 | 建議插入時機 |
| :--- | :--- | :--- | :--- |
| **Lab 1** | SOLID 原則與 Idiomatic Go | ★★☆☆☆ (2/5) | 講授完 SOLID 核心觀念與 Go 的 Interface 哲學後 |
| **Lab 2** | Design Pattern 辨識與 Go 特性 | ★★★☆☆ (3/5) | 講授完常見 Go 模式（Adapter, Decorator, Functional Options）後 |
| **Lab 3** | Spec 變更、TDD 與架構演進 | ★★★★☆ (4/5) | 講授完 TDD 流程、架構分層與 Cross-cutting concerns 處理後 |

---

## Lab 1 — SOLID + Idiomatic Go

### 1. 刻意加入的 Code Smells
- **SRP Violation (單一職責原則違背)**:
  `OrderServiceImpl.CreateOrder()` 同時負責參數驗證、折扣策略計算、持久化呼叫、發送通知與日誌記錄。
- **OCP Violation (開放封閉原則違背)**:
  折扣計算使用 `switch customerType`。若明天新增一個 `student_vip` 管道，必須修改此核心函式。
- **ISP Violation (介面隔離原則違背)**:
  定義了肥大的 `IOrderRepository`，包含 `Create`、`Update`、`Delete`、`Find`、`FindAll`、`Export`、`Count`，但 Service 僅使用 `Create`。
- **DIP Violation (依賴倒置原則違背)**:
  `OrderServiceImpl` 直接在建構子中寫死對 `NewOrderRepositoryImpl()` 的依賴。
- **Non-idiomatic Go (反 Go 風味命名)**:
  使用了 Java 風格的 `IOrderRepository` 介面命名與 `OrderRepositoryImpl` 實作類別命名。並且為 Struct 的所有欄位加上了無意義的 `GetID()` / `SetID()` 等 Getter/Setter。

### 2. 課堂引導與討論問題 (Questions)
- ❓ **「如果這個系統的折扣規則永遠不會改變，真的需要拆分它嗎？」**
  *(引導：重構是為了解決「變更的痛苦」。過度預測未來的設計也是一種 Smell (Over-engineering)。)*
- ❓ **「`IOrderRepository` 這個介面是誰定義的？是 Repository 還是 Service？」**
  *(引導：Go 介面的核心哲學是 **Consumer-defined interfaces**。Service 需要什麼行為，就在 Service 端定義小介面，而不是在 infrastructure 端定義大介面丟給別人實作。)*
- ❓ **「在 Go 中，我們何時該回傳 Interface，何時該回傳 Concrete Type？」**
  *(引導：Go 社群的常規是 **"Accept interfaces, return structs"**。回傳具體 struct 具有更好的可讀性與 compiler 優化潛力。)*

### 3. 預期的重構方案 (Expected Refactoring)
- **拆分介面**：將 `IOrderRepository` 拿掉，改在 `OrderService` 旁定義一個小介面：
  ```go
  type OrderSaver interface {
      SaveOrder(ctx context.Context, order *Order) error
  }
  ```
- **引入策略模式 (Strategy Pattern)**：將折扣策略包裝成 `DiscountStrategy` 介面：
  ```go
  type DiscountStrategy interface {
      Calculate(subTotal float64) float64
  }
  ```
  並由 `OrderService` 持有 `map[string]DiscountStrategy`，在外部進行依賴注入 (DIP)。
- **精簡物件**：消除 Getter/Setter，將 `Order` 的屬性直接公開（若它只是個單純的 DTO/Data Model），或維持封裝但只在必要時提供商業邏輯方法。
- **Idiomatic Error Wrapping**：將錯誤拋出時使用 `%w` 進行 Wrap。

---

## Lab 2 — Design Pattern Recognition

### 1. 刻意加入的 Code Smells
- **Switch 膨脹與強耦合**:
  `SendNotification()` 中包含了各大第三方 SDK（Email, LINE, Discord）的初始化與調用。
- **無關邏輯混雜**:
  Retry、Logging、Metrics 邏輯與業務邏輯緊密交織在同一個 switch 區塊，導致非常難以寫單體測試（Unit Test）。
- **SDK API 簽名不一致**:
  `EmailSDK.SendRawEmail(to, body)`、`LineSDK.PushMessage(userId, content)`、`DiscordSDK.SendWebhook(url, payload)` API 風格截然不同，無法直接統一呼叫。

### 2. 課堂引導與討論問題 (Questions)
- ❓ **「當我們需要新增 Slack 通知，並且要求 Slack 通知有 Retry 時，我們會被迫改動哪裡？」**
  *(引導：學生會發現必須修改 `SendNotification()` 本身，這再次違背了 OCP。)*
- ❓ **「我們真的需要為 Sender 定義一個 `interface` 嗎？還是 Go 的 `type Sender func(...)` 就夠了？」**
  *(引導：讓學生討論 Interface 與 Function Type 的優缺點。如果只有單一方法，Function Type 通常更精簡且好 Mock。)*
- ❓ **「如果未來要將 Metrics 從簡單計數器換成 Prometheus SDK，這段程式好改嗎？」**
  *(引導：說明如何透過 Adapter 與 Decorator 隔絕第三方依賴。)*

### 3. 預期的重構方案 (Expected Refactoring)
- **套用轉接器模式 (Adapter Pattern)**：
  設計一個統一的 `Sender` 介面：
  ```go
  type Sender interface {
      Send(ctx context.Context, target string, msg string) error
  }
  ```
  分別為 `EmailSDK`、`LineSDK`、`DiscordSDK` 實作轉接器類別（例如 `EmailAdapter`）。
- **套用裝飾者模式 (Decorator Pattern)**：
  將 Logging、Retry、Metrics 拆分成多個 `Sender` 的裝飾者：
  ```go
  type LoggingDecorator struct { next Sender }
  type RetryDecorator struct { next Sender }
  ```
  透過組合（Composition）的方式，實現「只有 external notification 有 retry，所有通知都有 logging」的需求。
- **套用 Functional Options Pattern**：
  若初始化設定（Retry 次數、Log 前綴等）增多，使用 Functional Options 來建構：
  ```go
  BuildSender(adapter, WithRetry(3), WithLogger("LINE-LOG"))
  ```

---

## Lab 3 — Spec + TDD + Architecture

### 1. 刻意加入的 Code Smells
- **扁平式邏輯耦合**:
  `CreatePayment()` 裡面直接用 `if req.Method != ...` 來判斷通道。
- **缺乏領域邊界 (Domain Boundary)**:
  商務驗證（Amount 限制）沒有被隔離在專屬的 Domain Model 或 Method 內，而是直接寫在 API Handler 入口。

### 2. 課堂引導與討論問題 (Questions)
- ❓ **「當新規格（LINE Pay 最大金額 10萬，Bank Transfer 最大金額 50萬）下達時，如果我們先寫實作再補測試，會遇到什麼問題？」**
  *(引導：引導學生體驗 TDD 的紅燈到綠燈流程。)*
- ❓ **「LINE Pay 需要 Retry，Credit Card 需要 Metrics，這是在 CreatePayment 內部寫 `if-else` 好，還是透過 Decorator 好？」**
  *(引導：把 Lab 2 學到的 Decorator 套用到 Lab 3 的實體 PaymentMethod，讓學生體會「模式可以跨領域組合複用」。)*

### 3. 預期的重構方案 (Expected Refactoring)
- **TDD 實踐**：
  在 `main_test.go` 中加入 `TestCreatePayment_NewSpecRequirements`，預先定義金額限制、LINE Pay 管道等測資，確保測試紅燈。
- **演進式架構**：
  將付款管道抽象化為 `PaymentMethod` 介面：
  ```go
  type PaymentMethod interface {
      Pay(amount int) error
  }
  ```
  在 `BankTransfer.Pay()` 和 `LinePay.Pay()` 中分別實作其最大金額限制邏輯。
- **Cross-cutting concerns 解決**：
  重複利用 Decorator 概念，宣告 `AuditLogger`、`RetryPayment`、`MetricsCollector` 來包裝 `PaymentMethod`，在 `init()` 或 Service 工廠內組裝成最終鏈條。

---

## 核心思考：SOLID / Design Pattern / Idiomatic Go 的映射關係

本工作坊的終極目標是讓學生理解：**SOLID 是指引，Idiomatic Go 是寫法，Design Pattern 是自然湧現的結果。**

```text
God Service (SRP Violation)   ──> 拆分成獨立小元件 (SRP)
Concrete Coupling (DIP)       ──> 透過構造子注入小介面 (DIP + Consumer-defined Interface)
switch-case (OCP Violation)    ──> Strategy Pattern (策略模式)
Incompatible SDK APIs         ──> Adapter Pattern (轉接器模式)
Cross-cutting Concerns        ──> Decorator Pattern (裝飾者模式) / Middleware
Complex Constructors          ──> Functional Options Pattern (Go 特色模式)
```
