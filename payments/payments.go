package payments

type PaymentMethod interface {
	Pay(usd int) int
	Cancel(id int)
}

type PaymentModule struct {
	paymentMethod PaymentMethod
}

func NewPaymentModule(paymentMethod PaymentMethod) *PaymentModule {
	return &PaymentModule{
		paymentMethod: paymentMethod,
	}
}

// Метод Pay()
// Принимает:
// 1. Описание оплаты
// 2. Сумма оплаты
// Возвращает
// 1. ID проведенной операции
func (p PaymentModule) Pay(description string, usd int) int {
	id := p.paymentMethod.Pay(usd) // провели оплату

}

// Метод Cancel()
// Принимает:
// 1. ID проведенной операции
// Возвращает
// - ничего
func (p PaymentModule) Cancel() {}

// Метод Info()
// Принимает:
// 1. ID операции
// Возвращает:
// Информацию о проведенной операции
func (p PaymentModule) Info() {}

// Метод AllInfo()
// Принимает:
// 1. Ничего не принимает
// Возвращает:
// 1. Возвращает информацию о всех проведенных операциях
func (p PaymentModule) AllInfo() {}
