package client

import (
	"errors"
	"fmt"
)

// CreditCardClient simulates a Credit Card service provider SDK.
type CreditCardClient struct{}

func (c *CreditCardClient) Charge(cardToken string, amount int) (string, error) {
	if cardToken == "" {
		return "", errors.New("credit card token is required")
	}
	if amount <= 0 {
		return "", errors.New("charge amount must be greater than 0")
	}
	fmt.Printf("[CreditCard SDK] Charged %d using token %s\n", amount, cardToken)
	return "tx_cc_884920", nil
}

// BankClient simulates a Direct Bank Transfer provider SDK.
type BankClient struct{}

func (b *BankClient) CreateTransfer(account string, amount int64, description string) (string, error) {
	if account == "" {
		return "", errors.New("bank account number is required")
	}
	if amount <= 0 {
		return "", errors.New("transfer amount must be positive")
	}
	fmt.Printf("[Bank SDK] Transferred %d to account %s\n", amount, account)
	return "tx_bank_382901", nil
}

// LinePayClient simulates a LINE Pay provider SDK (New Requirement).
type LinePayClient struct{}

func (l *LinePayClient) Request(amount int, currency string, orderID string) (string, string, error) {
	if amount <= 0 {
		return "", "", errors.New("line pay: invalid amount")
	}
	if orderID == "" {
		return "", "", errors.New("line pay: order ID is required")
	}
	fmt.Printf("[LinePay SDK] Requesting payment of %d %s for order %s\n", amount, currency, orderID)
	return "tx_lp_901823", "0000", nil
}
