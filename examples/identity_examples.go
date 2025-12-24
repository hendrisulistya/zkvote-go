package main

import (
	"fmt"
	"log"

	"github.com/JoSoft/zkvote/internal/crypto"
)

// Example 1: Using KeyPair Identity (Default)
func exampleKeyPairIdentity() {
	fmt.Println("=== Example 1: KeyPair Identity ===")

	// Create identity manager
	im := crypto.NewIdentityManager()

	// Generate a new keypair identity
	identity, err := im.CreateIdentity("keypair")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Identity Type: %s\n", identity.GetType())
	fmt.Printf("Identifier: %s\n", identity.GetIdentifier())
	fmt.Printf("Public Credential: %s\n", identity.GetPublicCredential())

	// Save to file
	err = im.SaveIdentity(identity, "examples/voter_keypair.id")
	if err != nil {
		log.Fatal(err)
	}

	// Load from file
	loadedIdentity, err := im.LoadIdentity("examples/voter_keypair.id")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Loaded Identity: %s\n", loadedIdentity.GetIdentifier())
	fmt.Println()
}

// Example 2: Using Fingerprint Identity (Single Fingerprint)
func exampleSingleFingerprintIdentity() {
	fmt.Println("=== Example 2: Single Fingerprint Identity ===")

	// Simulate fingerprint data (in real app, this comes from scanner)
	fingerprintData := []byte("simulated_fingerprint_minutiae_data_12345")

	// Create fingerprint identity
	identity, err := crypto.NewFingerprintIdentity(
		fingerprintData,
		map[string]interface{}{
			"device_id":     "scanner_001",
			"quality_score": 95,
			"finger":        "right_index",
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Identity Type: %s\n", identity.GetType())
	fmt.Printf("Identifier: %s\n", identity.GetIdentifier())

	// Save to file
	im := crypto.NewIdentityManager()
	err = im.SaveIdentity(identity, "examples/voter_fingerprint.id")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Fingerprint identity saved successfully")
	fmt.Println()
}

// Example 3: Using Multiple Fingerprints (10 fingers)
func exampleMultiFingerprintIdentity() {
	fmt.Println("=== Example 3: Multi-Fingerprint Identity (10 fingers) ===")

	// Simulate capturing 10 fingerprints
	var fingerprints [][]byte
	fingers := []string{
		"left_thumb", "left_index", "left_middle", "left_ring", "left_pinky",
		"right_thumb", "right_index", "right_middle", "right_ring", "right_pinky",
	}

	for i, finger := range fingers {
		// In real app, capture from scanner
		fpData := []byte(fmt.Sprintf("fingerprint_data_%s_%d", finger, i))
		fingerprints = append(fingerprints, fpData)
	}

	// Create multi-fingerprint identity
	identity, err := crypto.NewMultiFingerprintIdentity(
		fingerprints,
		map[string]interface{}{
			"device_id":        "scanner_pro_2000",
			"capture_date":     "2024-01-15",
			"average_quality":  92,
			"fingers_captured": fingers,
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Identity Type: %s\n", identity.GetType())
	fmt.Printf("Identifier: %s\n", identity.GetIdentifier())
	fmt.Printf("Fingerprints: 10\n")

	// Test signing and verification
	message := []byte("vote-for-candidate-0")
	signature, err := identity.Sign(message)
	if err != nil {
		log.Fatal(err)
	}

	valid := identity.Verify(message, signature)
	fmt.Printf("Signature Valid: %v\n", valid)

	// Save to file
	im := crypto.NewIdentityManager()
	err = im.SaveIdentity(identity, "examples/voter_10fingerprints.id")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Multi-fingerprint identity saved successfully")
	fmt.Println()
}

// Example 4: Custom Identity Provider
type CustomCardIdentity struct {
	cardNumber string
	pinHash    string
	identifier string
}

func (c *CustomCardIdentity) GetIdentifier() string {
	return c.identifier
}

func (c *CustomCardIdentity) GetPublicCredential() string {
	return c.cardNumber
}

func (c *CustomCardIdentity) Sign(message []byte) ([]byte, error) {
	// Implement custom signing logic
	return []byte(fmt.Sprintf("signature_%s_%s", c.cardNumber, c.pinHash)), nil
}

func (c *CustomCardIdentity) Verify(message []byte, signature []byte) bool {
	expected := fmt.Sprintf("signature_%s_%s", c.cardNumber, c.pinHash)
	return string(signature) == expected
}

func (c *CustomCardIdentity) Serialize() ([]byte, error) {
	return []byte(fmt.Sprintf(`{"type":"custom_card","card":"%s","pin":"%s","id":"%s"}`,
		c.cardNumber, c.pinHash, c.identifier)), nil
}

func (c *CustomCardIdentity) GetType() string {
	return "custom_card"
}

func exampleCustomIdentity() {
	fmt.Println("=== Example 4: Custom Card Identity ===")

	identity := &CustomCardIdentity{
		cardNumber: "1234-5678-9012-3456",
		pinHash:    "hashed_pin_value",
		identifier: "card_voter_001",
	}

	fmt.Printf("Identity Type: %s\n", identity.GetType())
	fmt.Printf("Card Number: %s\n", identity.GetPublicCredential())

	// Test signing
	message := []byte("test vote")
	signature, _ := identity.Sign(message)
	valid := identity.Verify(message, signature)
	fmt.Printf("Signature Valid: %v\n", valid)
	fmt.Println()
}

// Example 5: Listing Available Providers
func exampleListProviders() {
	fmt.Println("=== Example 5: Available Identity Providers ===")

	im := crypto.NewIdentityManager()
	providers := im.ListProviders()

	fmt.Println("Registered providers:")
	for _, provider := range providers {
		fmt.Printf("  - %s\n", provider)
	}
	fmt.Println()
}

func main() {
	fmt.Println("ZK Vote - Identity Provider Examples\n")

	// Run examples
	exampleKeyPairIdentity()
	exampleSingleFingerprintIdentity()
	exampleMultiFingerprintIdentity()
	exampleCustomIdentity()
	exampleListProviders()

	fmt.Println("All examples completed successfully!")
}
