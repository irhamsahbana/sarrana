package fee

import (
	"log"
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalculatePrice(t *testing.T) {
	tests := []struct {
		name             string
		actualPrice      decimal.Decimal
		feePercentage    decimal.Decimal
		fixedFee         decimal.Decimal
		chargeToCustomer bool
		expectedPrice    decimal.Decimal
		expectedBurden   decimal.Decimal
	}{
		{
			name:             "Fee charged to customer",
			actualPrice:      decimal.NewFromFloat(100.0),
			feePercentage:    decimal.NewFromFloat(0.029),
			fixedFee:         decimal.NewFromFloat(0.3),
			chargeToCustomer: true,
			expectedPrice:    decimal.NewFromFloat(103.2),
			expectedBurden:   decimal.NewFromFloat(0.0),
		},
		{
			name:             "Fee not charged to customer",
			actualPrice:      decimal.NewFromFloat(100.0),
			feePercentage:    decimal.NewFromFloat(0.12),
			fixedFee:         decimal.NewFromFloat(5.0),
			chargeToCustomer: false,
			expectedPrice:    decimal.NewFromFloat(100.0),
			expectedBurden:   decimal.NewFromFloat(15.0),
		},
		{
			name:             "Zero fee percentage charged to customer",
			actualPrice:      decimal.NewFromFloat(100.0),
			feePercentage:    decimal.NewFromFloat(0.0),
			fixedFee:         decimal.NewFromFloat(5.0),
			chargeToCustomer: true,
			expectedPrice:    decimal.NewFromFloat(105.0),
			expectedBurden:   decimal.NewFromFloat(0.0),
		},
		{
			name:             "Zero fixed fee charged not to customer",
			actualPrice:      decimal.NewFromFloat(100.0),
			feePercentage:    decimal.NewFromFloat(0.12),
			fixedFee:         decimal.NewFromFloat(0.0),
			chargeToCustomer: false,
			expectedPrice:    decimal.NewFromFloat(100.0),
			expectedBurden:   decimal.NewFromFloat(10.0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			priceForCustomer, companyBurden := CalculatePrice(tt.actualPrice, tt.feePercentage, tt.fixedFee, tt.chargeToCustomer)
			log.Printf("actualPrice: %v, feePercentage: %v, fixedFee: %v, chargeToCustomer: %v", tt.actualPrice, tt.feePercentage, tt.fixedFee, tt.chargeToCustomer)
			log.Printf("priceForCustomer: %v, companyBurden: %v", priceForCustomer, companyBurden)
			if !priceForCustomer.Equal(tt.expectedPrice) {
				t.Errorf("expected price for customer %v, got %v", tt.expectedPrice, priceForCustomer)
			}
			if !companyBurden.Equal(tt.expectedBurden) {
				t.Errorf("expected company burden %v, got %v", tt.expectedBurden, companyBurden)
			}
		})
	}
}
