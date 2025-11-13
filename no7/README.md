# Question 7 — Vehicle, Car, and Truck (Go OOP Simulation)

A Go implementation simulating an abstract `Vehicle` class with two concrete types: `Car` and `Truck`.  
Demonstrates how to model abstract classes, inheritance, and method overriding using Go interfaces and struct embedding.

## Features
- `Vehicle` interface simulating abstract class behavior
- `VehicleBase` struct holding shared fields (licensePlate, maxSpeed)
- `Car` and `Truck` structs extending `VehicleBase`
- Custom fuel consumption formulas:
  - Car: distance / fuelEfficiency  
  - Truck: (distance / fuelEfficiency) + (cargoWeight * 0.05)
- Getter & setter methods for all vehicle attributes

## Run
```bash
cd no7
go run main.go
```

### Output Example
```bash
License Plate: B1234CD, Max Speed: 180 km/h
Car Fuel Consumption (200 km): 13.33

License Plate: D9988EF, Max Speed: 120 km/h
Truck Fuel Consumption (200 km): 75
```

## Files
```bash
no7/
├── go.mod
└── main.go
└── README.md
```

## Core Concepts
- Interfaces = abstract behavior
- Struct embedding = inheritance simulation
- Method overriding per vehicle type