package db

import (
	"encoding/csv"
	"fmt"
	"os"
)

type Store struct {
	AreaCode  string
	StoreName string
	StoreID   string
}

var storeMaster map[string]Store

// LoadStoreMaster loads the store master data from a CSV file.
func LoadStoreMaster(filePath string) error {
	storeMaster = make(map[string]Store)

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open store master file: %w", err)
	}
	
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read store master file: %w", err)
	}
	
	// Skip header row and load records
	for i, record := range records {
		if i == 0 { // Skip the header row
			continue
		}
		
		if len(record) < 3 {
			return fmt.Errorf("invalid record at line %d", i+1) //or we can skip that entry and just continue; :) !
		}
		
		store := Store{
			AreaCode:  record[0],
			StoreName: record[1],
			StoreID:   record[2],
		}
		storeMaster[store.StoreID] = store // to create a mapping from storeID to store details
	}
	defer file.Close()
	return nil
}

// IsValidStore checks if a StoreID actually exists in the store master.
func IsValidStore(storeID string) bool {
	_, exists := storeMaster[storeID]
	return exists
}

// GetStoreDetails returns the details of a store by its StoreID using the map.
func GetStoreDetails(storeID string) (*Store, error) {
	store, exists := storeMaster[storeID]
	if !exists {
		return nil, fmt.Errorf("store ID %s not found", storeID)
	}
	return &store, nil
}
