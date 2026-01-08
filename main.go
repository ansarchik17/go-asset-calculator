package main

import "fmt"

type Valuable interface {
	InitialCostGet() float64
	CalculateDepreciation(years int) float64
}

type Computer struct {
	ID           string
	InitialCost  float64
	Processor    string
	PurchaseYear int
}

type Vehicle struct {
	ID          string
	InitialCost float64
	Brand       string
	Mileage     int
}

func (computer Computer) InitialCostGet() float64 {
	return computer.InitialCost
}

func (vehicle Vehicle) InitialCostGet() float64 {
	return vehicle.InitialCost
}

func (computer *Computer) CalculateDepreciation(years int) float64 {
	newCost := computer.InitialCost - (computer.InitialCost * 0.1 * float64(years))
	if newCost < 0 {
		return 0.0
	}
	return newCost
}

func (vehicle *Vehicle) CalculateDepreciation(years int) float64 {
	newValue := vehicle.InitialCost - (vehicle.InitialCost * 0.1 * float64(years))
	if newValue < 0 {
		return 0.0
	}
	return newValue
}

func main() {
	assetRegistry := make(map[string]Valuable)

	comp1 := Computer{
		ID:           "comp1",
		InitialCost:  101.56,
		Processor:    "computer",
		PurchaseYear: 2018,
	}

	assetRegistry[comp1.ID] = &comp1

	comp2 := Computer{
		ID:           "comp2",
		InitialCost:  255.90,
		Processor:    "monitor",
		PurchaseYear: 2022,
	}

	assetRegistry[comp2.ID] = &comp2

	comp3 := Computer{
		ID:           "comp3",
		InitialCost:  483.30,
		Processor:    "Rust",
		PurchaseYear: 2025,
	}

	assetRegistry[comp3.ID] = &comp3

	vehicle1 := Vehicle{
		ID:          "vehicle1",
		InitialCost: 293.45,
		Brand:       "Toyota",
		Mileage:     200,
	}

	assetRegistry[vehicle1.ID] = &vehicle1

	vehicle2 := Vehicle{
		ID:          "vehicle2",
		InitialCost: 342.69,
		Brand:       "Huyndai",
		Mileage:     350,
	}

	assetRegistry[vehicle2.ID] = &vehicle2

	vehicle3 := Vehicle{
		ID:          "vehicle3",
		InitialCost: 599.20,
		Brand:       "Cruiser",
		Mileage:     200,
	}

	assetRegistry[vehicle3.ID] = &vehicle3

	for i, value := range assetRegistry {
		fmt.Printf("Initial cost of %s was: %.2f and new cost turned out: %.2f\n", i, value.InitialCostGet(), value.CalculateDepreciation(3))
	}
}
