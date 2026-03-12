package main

import (
	"fmt"
	"strings"
)

// ── STRUCTS ──────────────────────────────────────────────────────────────────

// Contact is a custom type that groups related data together.
// Think of it like a blueprint for a single contact card.
type Contact struct {
	Name  string
	Phone string
	Email string
}

// ContactBook holds a slice (list) of contacts.
// This is our "database" — it lives in memory while the program runs.
type ContactBook struct {
	Contacts []Contact
}

// ── METHODS ──────────────────────────────────────────────────────────────────

// Add appends a new contact to the book.
// Note the *ContactBook (pointer receiver) — this means we're modifying
// the actual book, not a copy of it. Without *, changes wouldn't stick!
func (cb *ContactBook) Add(name, phone, email string) {
	newContact := Contact{
		Name:  name,
		Phone: phone,
		Email: email,
	}
	cb.Contacts = append(cb.Contacts, newContact)
	fmt.Printf("✔  Added contact: %s\n", name)
}

// List prints all contacts in the book.
// Value receiver (no *) — we're only reading, not changing anything.
func (cb ContactBook) List() {
	if len(cb.Contacts) == 0 {
		fmt.Println("  (No contacts yet)")
		return
	}
	for i, c := range cb.Contacts {
		fmt.Printf("  %d. %-15s  📞 %-15s  ✉  %s\n", i+1, c.Name, c.Phone, c.Email)
	}
}

// Find searches for a contact by name (case-insensitive).
// Returns the contact and a bool — a common Go pattern for "found or not".
func (cb ContactBook) Find(name string) (Contact, bool) {
	for _, c := range cb.Contacts {
		if strings.EqualFold(c.Name, name) {
			return c, true
		}
	}
	return Contact{}, false
}

// Delete removes a contact by name.
// Uses a pointer receiver because we're modifying the slice.
func (cb *ContactBook) Delete(name string) {
	for i, c := range cb.Contacts {
		if strings.EqualFold(c.Name, name) {
			// Rebuild the slice without the deleted contact
			cb.Contacts = append(cb.Contacts[:i], cb.Contacts[i+1:]...)
			fmt.Printf("✔  Deleted contact: %s\n", name)
			return
		}
	}
	fmt.Printf("  Contact \"%s\" not found.\n", name)
}

// ── MAIN ─────────────────────────────────────────────────────────────────────

func main() {
	fmt.Println("====== Mini Contact Book ======")
	fmt.Println()

	// Create a new empty ContactBook (struct literal)
	book := ContactBook{}

	// ── Add contacts ──
	fmt.Println("--- Adding Contacts ---")
	book.Add("Kareem", "555-0101", "kareem@example.com")
	book.Add("Ibrahim",  "555-0202", "ibrahim@example.com")
	book.Add("Adekunle", "555-0303", "adekunle@example.com")
	fmt.Println()

	// ── List all contacts ──
	fmt.Println("--- All Contacts ---")
	book.List()
	fmt.Println()

	// ── Find a contact ──
	fmt.Println("--- Finding \"Ibrahim\" ---")
	if contact, found := book.Find("Ibrahim"); found {
		fmt.Printf("  Found! Phone: %s  Email: %s\n", contact.Phone, contact.Email)
	} else {
		fmt.Println("  Contact not found.")
	}
	fmt.Println()

	// ── Search for someone who doesn't exist ──
	fmt.Println("--- Finding \"Ghost\" ---")
	if _, found := book.Find("Ghost"); !found {
		fmt.Println("  Contact not found.")
	}
	fmt.Println()

	// ── Delete a contact ──
	fmt.Println("--- Deleting \"Adekunle\" ---")
	book.Delete("Adekunle")
	fmt.Println()

	// ── List again to confirm deletion ──
	fmt.Println("--- Contacts After Deletion ---")
	book.List()
	fmt.Println()

	fmt.Println("====== Done! ======")
}
