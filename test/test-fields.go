package main

import (
	"context"
	"filter-fields-data-extension/salesforce"
	"fmt"
	"log"
	"strings"
)

// Test function to check if we can get fields for a specific DE
func main() {
	config := salesforce.Config{
		AuthBaseUrl:  "https://YOUR_SUBDOMAIN.auth.marketingcloudapis.com",
		RestBaseUrl:  "https://YOUR_SUBDOMAIN.rest.marketingcloudapis.com",
		AccountId:    "YOUR_ACCOUNT_ID",
		ClientId:     "YOUR_CLIENT_ID",
		ClientSecret: "YOUR_CLIENT_SECRET",
	}

	client := salesforce.NewSalesforceClient(config)
	ctx := context.Background()

	// Test with a sample DE ID (replace with your actual Data Extension ID)
	testID := "YOUR_DATA_EXTENSION_ID"

	fmt.Printf("Testing fields API for DE ID: %s\n", testID)

	fields, err := client.GetDataExtensionFields(ctx, testID)
	if err != nil {
		log.Fatal("Error getting fields:", err)
	}

	fmt.Printf("Success! Found %d fields:\n", len(fields))
	for i, field := range fields {
		fmt.Printf("  %d. Name: %s, Type: %s, ID: %s\n", i+1, field.Name, field.Type, field.ID)
	}

	// Test field matching
	targetFields := []string{"Email", "email", "EMAIL", "ClientID", "grupo"}

	fmt.Println("\nTesting field matching:")
	for _, target := range targetFields {
		found := false
		for _, field := range fields {
			if strings.ToLower(strings.TrimSpace(field.Name)) == strings.ToLower(strings.TrimSpace(target)) {
				fmt.Printf("✓ Target '%s' matches field '%s'\n", target, field.Name)
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("✗ Target '%s' not found\n", target)
		}
	}
}
