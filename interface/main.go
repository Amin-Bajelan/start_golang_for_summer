
package main

import "fmt"

type PaymentMethode interface {
    pay()
}

type CardPayment struct {
    Last4 string
}

type WalletPayment struct {
    WalletID string
}

func (c *CardPayment) pay() {
    fmt.Println("Paying with card ending in:", c.Last4)
}

func (w *WalletPayment) pay() {
    fmt.Println("Paying with wallet:", w.WalletID)
}

func checkout(p PaymentMethode) {
    p.pay()
}

func main() {
    card := CardPayment{Last4: "1234"}
    wallet := WalletPayment{WalletID: "WALLET-123"}

    checkout(&card)
    checkout(&wallet)
}
