package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"filter-fields-data-extension/salesforce"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type FilteredDataExtension struct {
	ID           string
	Key          string
	Name         string
	MatchedField string
}

func main() {
	var baseDir string

	execPath, err := os.Executable()
	if err != nil {
		log.Fatal("Could not get executable path:", err)
	}
	execDir := filepath.Dir(execPath)

	workDir, err := os.Getwd()
	if err != nil {
		log.Fatal("Could not get working directory:", err)
	}

	if strings.Contains(execDir, "go-build") || strings.Contains(execDir, "T\\") {
		baseDir = workDir // Use working directory when using go run
	} else {
		baseDir = execDir // Use executable directory when running compiled binary
	}

	logFile, err := os.OpenFile(filepath.Join(baseDir, "output.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)

	fieldNames := getFieldNamesFromInput()
	if len(fieldNames) == 0 {
		log.Println("No field names provided. Exiting.")
		return
	}

	log.Printf("Start search for fields: %v", fieldNames)

	config := salesforce.Config{
		AuthBaseUrl:  "https://YOUR_SUBDOMAIN.auth.marketingcloudapis.com",
		RestBaseUrl:  "https://YOUR_SUBDOMAIN.rest.marketingcloudapis.com",
		AccountId:    "YOUR_ACCOUNT_ID",
		ClientId:     "YOUR_CLIENT_ID",
		ClientSecret: "YOUR_CLIENT_SECRET",
	}
	client := salesforce.NewSalesforceClient(config)
	ctx := context.Background()

	log.Println("Fetching all Data Extensions...")
	dataExtensions, err := client.GetAllDataExtensions(ctx)
	if err != nil {
		log.Fatal("Error fetching Data Extensions:", err)
	}

	log.Printf("Found %d Data Extensions. Looking for fields...", len(dataExtensions))

	filteredDEs := processDataExtensionsInParallel(ctx, client, dataExtensions, fieldNames)

	if len(filteredDEs) == 0 {
		log.Println("No Data Extensions found with the specified fields.")
		return
	}

	csvPath := filepath.Join(baseDir, fmt.Sprintf("filtered_data_extensions_%s.csv", time.Now().Format("20060102_150405")))
	err = exportToCSV(filteredDEs, csvPath)
	if err != nil {
		log.Fatal("Error exporting to CSV:", err)
	}

	log.Printf("Results exported to: %s", csvPath)
	log.Printf("Found %d Data Extensions with matching fields out of %d total Data Extensions.", len(filteredDEs), len(dataExtensions))

	fieldStats := make(map[string]int)
	for _, de := range filteredDEs {
		matchedFields := strings.Split(de.MatchedField, ", ")
		for _, targetField := range fieldNames {
			for _, matchedField := range matchedFields {
				if strings.EqualFold(strings.TrimSpace(matchedField), strings.TrimSpace(targetField)) {
					fieldStats[targetField]++
					break
				}
			}
		}
	}

	log.Println("Field occurrence statistics:")
	for _, fieldName := range fieldNames {
		if count, exists := fieldStats[fieldName]; exists {
			log.Printf("  - %s: found in %d Data Extensions", fieldName, count)
		} else {
			log.Printf("  - %s: found in 0 Data Extensions", fieldName)
		}
	}
}

func getFieldNamesFromInput() []string {
	args := os.Args[1:]

	if len(args) > 0 {
		return args
	}

	fmt.Println("Enter field names to search for (separated by commas):")
	fmt.Println("Example: clientid, email, customerkey")
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		return nil
	}

	input := scanner.Text()
	if strings.TrimSpace(input) == "" {
		return nil
	}

	fields := strings.Split(input, ",")
	var cleanFields []string
	for _, field := range fields {
		trimmed := strings.TrimSpace(field)
		if trimmed != "" {
			cleanFields = append(cleanFields, trimmed)
		}
	}

	return cleanFields
}

func exportToCSV(filteredDEs []FilteredDataExtension, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	err = writer.Write([]string{"ID", "Key", "Name", "Matched Field"})
	if err != nil {
		return err
	}

	for _, de := range filteredDEs {
		err = writer.Write([]string{de.ID, de.Key, de.Name, de.MatchedField})
		if err != nil {
			return err
		}
	}

	return nil
}

func processDataExtensionsInParallel(ctx context.Context, client *salesforce.SalesforceClient, dataExtensions []salesforce.DataExtension, fieldNames []string) []FilteredDataExtension {
	const numWorkers = 20
	totalDEs := len(dataExtensions)

	jobChan := make(chan salesforce.DataExtension, numWorkers*2) // Buffer for better performance
	resultChan := make(chan FilteredDataExtension, 100)          // Buffer for results
	doneChan := make(chan bool)
	progressChan := make(chan int, numWorkers)

	var wg sync.WaitGroup
	var resultsMap = make(map[string]FilteredDataExtension)
	var mutex sync.Mutex
	var processedCount int

	go func() {
		for range progressChan {
			processedCount++
			if processedCount%100 == 0 || processedCount == totalDEs {
				log.Printf("Progress: %d/%d Data Extensions processed (%.1f%%)",
					processedCount, totalDEs, float64(processedCount)/float64(totalDEs)*100)
			}
		}
	}()

	go func() {
		for result := range resultChan {
			mutex.Lock()
			resultsMap[result.ID] = result
			mutex.Unlock()
		}
		doneChan <- true
	}()

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			workerProcessedCount := 0

			for de := range jobChan {
				workerProcessedCount++

				fields, err := client.GetDataExtensionFields(ctx, de.ID)
				if err != nil {
					log.Printf("Worker %d: Error getting fields for DE %s: %v", workerID, de.Name, err)
					progressChan <- 1 // Count as processed even if error
					continue
				}

				var matchedFields []string
				for _, targetField := range fieldNames {
					for _, field := range fields {
						if strings.EqualFold(strings.TrimSpace(field.Name), strings.TrimSpace(targetField)) {
							matchedFields = append(matchedFields, field.Name)
							break
						}
					}
				}

				if len(matchedFields) > 0 {
					result := FilteredDataExtension{
						ID:           de.ID,
						Key:          de.Key,
						Name:         de.Name,
						MatchedField: strings.Join(matchedFields, ", "),
					}
					resultChan <- result
				}

				progressChan <- 1

				time.Sleep(50 * time.Millisecond)
			}
		}(i)
	}

	startTime := time.Now()

	go func() {
		for _, de := range dataExtensions {
			jobChan <- de
		}
		close(jobChan)
	}()

	wg.Wait()
	close(resultChan)
	close(progressChan)

	<-doneChan

	var results []FilteredDataExtension
	for _, result := range resultsMap {
		results = append(results, result)
	}

	duration := time.Since(startTime)
	log.Printf("✅ Processing completed in %v. Found %d matching Data Extensions.", duration, len(results))
	return results
}
