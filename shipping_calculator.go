package main

type ShippingCalculator struct {
	strategy ShippingStrategy
}

func (sc *ShippingCalculator) SetStrategy(strategy ShippingStrategy) {
	sc.strategy = strategy
}

func (sc *ShippingCalculator) Calculate(context string) string {
	if sc.strategy == nil {
		return "No strategy set"
	}
	return sc.strategy.CalculateCost(context)
}
