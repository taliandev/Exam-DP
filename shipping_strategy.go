package main

type ShippingStrategy interface {
	CalculateCost(context string) string
}

type StandardShipping struct{}

func (s *StandardShipping) CalculateCost(context string) string {
	return "$25.00"
}

type ExpressShipping struct{}

func (e *ExpressShipping) CalculateCost(context string) string {
	return "$45.00"
}

type OvernightShipping struct{}

func (o *OvernightShipping) CalculateCost(context string) string {
	return "$70.00"
}

type PlaneShipping struct{}

func (p *PlaneShipping) CalculateCost(context string) string {
	return "$100.00"
}
