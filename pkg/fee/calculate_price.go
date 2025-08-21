package fee

import (
	"github.com/shopspring/decimal"
)

// CalculatePrice calculates the price for the customer and the company burden
// based on the actual price, fee percentage, fixed fee and whether the fee
// should be charged to the customer or not.

// actualPrice: the actual price of the product (currency)
// feePercentage: the fee percentage to be applied to the actual price (e.g. 0.12 for 12%)
// fixedFee: the fixed fee to be applied to the actual price (currency)
// chargeToCustomer: whether the fee should be charged to the customer or not
// priceForCustomer: the price to be charged to the customer
// CompanyBurden: the burden for the company
func CalculatePrice(
	actualPrice decimal.Decimal,
	feePercentage decimal.Decimal,
	fixedFee decimal.Decimal,
	chargeToCustomer bool) (
	priceForCustomer decimal.Decimal,
	CompanyBurden decimal.Decimal,

) {
	burden := actualPrice.Mul(feePercentage).Add(fixedFee)

	if chargeToCustomer {
		priceForCustomer = actualPrice.Add(burden)
	} else {
		priceForCustomer = actualPrice
		CompanyBurden = burden
	}

	return priceForCustomer, CompanyBurden
}
