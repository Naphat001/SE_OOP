package main

import "fmt"

type Computer interface {
	Start()
	ShutDown()
}

type Laptop struct {
	Brand string
	RAM   string
	OS    string
}

func (l Laptop) Start() {
	fmt.Println("Starting Laptop:", l.Brand, "with", l.RAM, "RAM running", l.OS)
}

func (l Laptop) ShutDown() {
	fmt.Println("Shutting down Laptop:", l.Brand)
}

type Desktop struct {
	Brand   string
	Storage string
	OS      string
}

func (d Desktop) Start() {
	fmt.Println("Powering on Desktop:", d.Brand, "with", d.Storage, "storage running", d.OS)
}

func (d Desktop) ShutDown() {
	fmt.Println("Shutting down Desktop:", d.Brand)
}

func main() {
	var myComputer Computer

	myComputer = Laptop{
		Brand: "Dell",
		RAM:   "16GB",
		OS:    "Windows 11",
	}
	myComputer.Start()
	myComputer.ShutDown()

	myComputer = Desktop{
		Brand:   "HP",
		Storage: "1TB SSD",
		OS:      "Ubuntu Linux",
	}
	myComputer.Start()
	myComputer.ShutDown()
}
