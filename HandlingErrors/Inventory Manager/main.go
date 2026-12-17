package main

import (
	"errors"
	"fmt"
)

type Item struct {
	name     string
	quantity int
}

type Inventory map[string]Item

const MaxInventorySize = 10

func addItem(inv Inventory, name string, quantity int) error {
	// TODO: Complete the addItem function
	if _, exist := inv[name]; exist {
		return fmt.Errorf("item %q already exist", name)
	}
	if len(inv) >= MaxInventorySize {
		return &InventoryFullError{inventorySize: len(inv)}
	}
	inv[name] = Item{
		name:     name,
		quantity: quantity,
	}

	return nil
}

func wrapError(err error, message string) error {
	// TODO: Complete the wrapError function
	return fmt.Errorf("%s: %w:", message, err)
}

func printErrorChain(err error) {
	// TODO: Complete the printErrorChain function
	if err == nil {
		return
	}
	fmt.Println(err)
	printErrorChain(errors.Unwrap(err))
}

func removeItem(inv Inventory, name string) error {
	// TODO: Complete the removeItem function
	if _, exists := inv[name]; !exists {
		return wrapError(errors.New("item does not exist"), name)
	}
	delete(inv, name)
	return nil
}

type InventoryFullError struct {
	// TODO: Complete the InventoryFullError struct
	inventorySize int
}

func (e InventoryFullError) Error() string {
	// TODO: Complete the InventoryFullError Error method
	return fmt.Sprintf("Inventory is full. Current Size: %d", e.inventorySize)
}

func updateItemQuantity(inv Inventory, name string, quantity int) {
	// TODO: Complete the updateItemQuantity function
	item, exists := inv[name]
	if !exists {
		fmt.Printf("Item empty: %s \n", item.name)
		panic(fmt.Sprintf("it can not be uploaded %q", name))
	}
	item.quantity = quantity
	inv[name] = item
}

func main() {
	inventory := make(Inventory)
	// TODO: Defer a function to recover from a panic
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovery from panics: ", r)
		}
	}()

	if err := addItem(inventory, "apple", 5); err != nil {
		fmt.Printf("Error adding apple: %v\n", err)
	}

	if err := addItem(inventory, "banana", 7); err != nil {
		fmt.Printf("Error adding banana: %v\n", err)
	}

	fmt.Println("\nRemoving non-existent item from inventory: orange")
	if err := removeItem(inventory, "orange"); err != nil {
		printErrorChain(err)
	}

	updateItemQuantity(inventory, "apple", 10)

	for i := range 9 {
		if err := addItem(inventory, string(i), 1); err != nil {
			fmt.Printf("Error adding new item: %v\n", err)
		}
	}

	fmt.Println("\nAttempting to update non-existent item: orange")
	updateItemQuantity(inventory, "orange", 5)
}
