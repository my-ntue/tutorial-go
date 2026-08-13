# Go Refactoring Workshop

本專案旨在提供一系列專為 Golang 設計的 Refactoring 練習。透過刻意設計的 Code Smells 與需求變更，幫助學生實際體會 SOLID 原則、Design Patterns、Idiomatic Go 與 TDD 在面對需求改變時的真實價值。

## 專案結構

- `lab01-solid/`: Lab 1 — SOLID 原則與 Idiomatic Go 的實作練習。
- `lab02-patterns/`: Lab 2 — Design Pattern 辨識與 Functional Options 實作練習。
- `lab03-spec/`: Lab 3 — Spec、TDD 與架構演進實作練習。
- `instructor/`: 講師資源，包含各 Lab 的 `before` 與 `after` 完整程式碼與 `teaching-guide.md` 教學指南。

## 執行與測試

在根目錄或各 Lab 子目錄下：

```bash
# 執行測試
go test ./...

# 檢查程式碼風格
gofmt -s -d .

# 靜態檢查
go vet ./...
```
