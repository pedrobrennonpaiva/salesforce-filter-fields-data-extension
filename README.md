# 🔍 Salesforce Data Extensions Field Filter

A powerful Go-based tool to search and filter Salesforce Marketing Cloud Data Extensions by specific field names. This utility helps marketing teams and developers quickly identify which Data Extensions contain specific fields across their entire Marketing Cloud instance.

[![Go Version](https://img.shields.io/badge/Go-1.19+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## ✨ Features

- 🚀 **Fast Parallel Processing**: Utilizes concurrent workers for efficient API calls
- 🔍 **Smart Field Matching**: Case-insensitive field name matching
- 📊 **Detailed Statistics**: Shows field occurrence statistics across all Data Extensions
- 📄 **CSV Export**: Generates organized CSV reports with results
- 🎯 **Flexible Search**: Search for multiple fields simultaneously (OR operation)
- 📝 **Comprehensive Logging**: Detailed execution logs for troubleshooting

## 🚀 Quick Start

### Prerequisites

- Go 1.19 or higher
- Valid Salesforce Marketing Cloud credentials with API access
- Data Extensions read permissions

### Configuration

1. Clone this repository
2. Update the configuration in `main.go` with your Salesforce Marketing Cloud credentials:

```go
config := salesforce.Config{
    AuthBaseUrl:  "https://YOUR_SUBDOMAIN.auth.marketingcloudapis.com",
    RestBaseUrl:  "https://YOUR_SUBDOMAIN.rest.marketingcloudapis.com",
    AccountId:    "YOUR_ACCOUNT_ID",
    ClientId:     "YOUR_CLIENT_ID",
    ClientSecret: "YOUR_CLIENT_SECRET",
}
```

### Installation & Usage

#### Option 1: Run directly with Go
```bash
go run main.go clientid email customerkey
```

#### Option 2: Build and run executable
```bash
# Build the application
go build -o salesforce-field-filter

# Run with field names as arguments
./salesforce-field-filter clientid email customerkey

# Or run without arguments for interactive mode
./salesforce-field-filter
```

## 📋 Usage Examples

### Command Line Arguments
```bash
# Search for single field
./salesforce-field-filter email

# Search for multiple fields
./salesforce-field-filter clientid email customerkey firstname lastname
```

### Interactive Mode
If you run the program without arguments, it will prompt you to enter field names:
```
Enter field names to search for (separated by commas):
Example: clientid, email, customerkey
> clientid, email, customerkey
```

## 📊 Output

The program generates several outputs:

### 1. Console Output
Real-time progress updates and statistics:
```
2024-01-15 10:30:00 Start search for fields: [clientid, email]
2024-01-15 10:30:05 Fetching all Data Extensions...
2024-01-15 10:30:10 Found 1,250 Data Extensions. Looking for fields...
Progress: 100/1250 Data Extensions processed (8.0%)
Progress: 200/1250 Data Extensions processed (16.0%)
...
✅ Processing completed in 2m30s. Found 45 matching Data Extensions.
```

*See `output_example.txt` for a complete sample execution log.*

### 2. CSV Report
A timestamped CSV file with detailed results:
- **ID**: Data Extension unique identifier
- **Key**: Data Extension external key
- **Name**: Data Extension display name
- **Matched Field**: Field name(s) found (comma-separated if multiple)

*See `filtered_data_extensions_example.csv` for a sample output format.*

### 3. Field Statistics
Summary of field occurrences:
```
Field occurrence statistics:
  - clientid: found in 30 Data Extensions
  - email: found in 45 Data Extensions
  - customerkey: found in 12 Data Extensions
```

## 🏗️ Build Instructions

### Cross-Platform Builds

#### Windows
```bash
GOOS=windows GOARCH=amd64 go build -o salesforce-field-filter.exe
```

#### macOS
```bash
GOOS=darwin GOARCH=amd64 go build -o salesforce-field-filter
```

#### Linux
```bash
GOOS=linux GOARCH=amd64 go build -o salesforce-field-filter
```

## 🔧 Configuration

### Environment Variables (Optional)
You can also use environment variables instead of hardcoding credentials:

```bash
export SF_AUTH_BASE_URL="https://YOUR_SUBDOMAIN.auth.marketingcloudapis.com"
export SF_REST_BASE_URL="https://YOUR_SUBDOMAIN.rest.marketingcloudapis.com"
export SF_ACCOUNT_ID="YOUR_ACCOUNT_ID"
export SF_CLIENT_ID="YOUR_CLIENT_ID"
export SF_CLIENT_SECRET="YOUR_CLIENT_SECRET"
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## ⚠️ Disclaimer

This tool is not officially affiliated with Salesforce. Use at your own risk and ensure you have proper permissions to access your Marketing Cloud data.
