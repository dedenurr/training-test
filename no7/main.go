package main

import (
	"fmt"
)

// =========================
// Abstract Vehicle
// =========================

// Abstract interface
type Vehicle interface {
	SetMaxSpeed(speed int)
	GetMaxSpeed() int
	CalculateFuelConsumption(distance int) float64
	DisplayInfo()
}

// Base struct (simulates the abstract class fields)
type VehicleBase struct {
	licensePlate string
	maxSpeed     int
}

// Constructor
func NewVehicleBase(licensePlate string) VehicleBase {
	return VehicleBase{licensePlate: licensePlate}
}

// Concrete function available to all vehicles
func (v *VehicleBase) DisplayInfo() {
	fmt.Printf("License Plate: %s, Max Speed: %d km/h\n", v.licensePlate, v.maxSpeed)
}

// =========================
// Car (extends Vehicle)
// =========================

type Car struct {
	VehicleBase
	fuelEfficiency int // kilometers per liter
}

func NewCar(licensePlate string, fuelEfficiency int) *Car {
	return &Car{
		VehicleBase:    NewVehicleBase(licensePlate),
		fuelEfficiency: fuelEfficiency,
	}
}

func (c *Car) SetMaxSpeed(speed int) {
	c.maxSpeed = speed
}

func (c *Car) GetMaxSpeed() int {
	return c.maxSpeed
}

func (c *Car) CalculateFuelConsumption(distance int) float64 {
	return float64(distance) / float64(c.fuelEfficiency)
}

func (c *Car) SetFuelEfficiency(eff int) {
	c.fuelEfficiency = eff
}

func (c *Car) GetFuelEfficiency() int {
	return c.fuelEfficiency
}

// =========================
// Truck (extends Vehicle)
// =========================

type Truck struct {
	VehicleBase
	fuelEfficiency int // km per liter
	cargoWeight    int // kilograms
}

func NewTruck(licensePlate string, fuelEfficiency int, cargoWeight int) *Truck {
	return &Truck{
		VehicleBase:    NewVehicleBase(licensePlate),
		fuelEfficiency: fuelEfficiency,
		cargoWeight:    cargoWeight,
	}
}

func (t *Truck) SetMaxSpeed(speed int) {
	t.maxSpeed = speed
}

func (t *Truck) GetMaxSpeed() int {
	return t.maxSpeed
}

// (distance / fuelEfficiency) + (cargoWeight * 0.05)
func (t *Truck) CalculateFuelConsumption(distance int) float64 {
	base := float64(distance) / float64(t.fuelEfficiency)
	extra := float64(t.cargoWeight) * 0.05
	return base + extra
}

func (t *Truck) SetFuelEfficiency(eff int) {
	t.fuelEfficiency = eff
}

func (t *Truck) GetFuelEfficiency() int {
	return t.fuelEfficiency
}

func (t *Truck) SetCargoWeight(w int) {
	t.cargoWeight = w
}

func (t *Truck) GetCargoWeight() int {
	return t.cargoWeight
}

// =========================
// Demo main()
// =========================

func main() {
	car := NewCar("B1234CD", 15)
	car.SetMaxSpeed(180)
	car.DisplayInfo()
	fmt.Println("Car Fuel Consumption (200 km):", car.CalculateFuelConsumption(200))

	fmt.Println()

	truck := NewTruck("D9988EF", 8, 1000)
	truck.SetMaxSpeed(120)
	truck.DisplayInfo()
	fmt.Println("Truck Fuel Consumption (200 km):", truck.CalculateFuelConsumption(200))
}
