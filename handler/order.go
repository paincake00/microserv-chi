package handler

import (
	"fmt"
	"net/http"
)

type Order struct{}

// CRUD handlers for Order

func (o *Order) Create(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create Order")
}

func (o *Order) List(w http.ResponseWriter, r *http.Request) {
	fmt.Println("List Orders")
}

func (o *Order) GetById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get Order by id")
}

func (o *Order) UpdateById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update Order by id")
}

func (o *Order) DeleteById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete Order by id")
}
