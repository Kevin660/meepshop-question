#!/bin/bash

# Banking API Test Script
# This script demonstrates the banking API functionality

BASE_URL="http://localhost:8080"

echo "🏦 Banking API Test Script"
echo "=========================="
echo ""

# Function to make HTTP requests
make_request() {
    local method=$1
    local url=$2
    local data=$3
    
    if [ -n "$data" ]; then
        curl -s -X $method "$url" \
            -H "Content-Type: application/json" \
            -d "$data"
    else
        curl -s -X $method "$url"
    fi
}

# Function to extract JSON value
extract_value() {
    local json=$1
    local key=$2
    echo "$json" | grep -o "\"$key\":\"[^\"]*\"" | cut -d'"' -f4
}

# Function to extract numeric value
extract_number() {
    local json=$1
    local key=$2
    echo "$json" | grep -o "\"$key\":[0-9.]*" | cut -d':' -f2
}

echo "1. Testing Health Check..."
health_response=$(make_request "GET" "$BASE_URL/health")
echo "Health Check: $health_response"
echo ""

echo "2. Creating Account 1 (John Doe with $1000)..."
account1_response=$(make_request "POST" "$BASE_URL/api/v1/accounts" '{"name": "John Doe", "balance": 1000.0}')
echo "Account 1: $account1_response"
account1_id=$(extract_value "$account1_response" "id")
echo "Account 1 ID: $account1_id"
echo ""

echo "3. Creating Account 2 (Jane Smith with $500)..."
account2_response=$(make_request "POST" "$BASE_URL/api/v1/accounts" '{"name": "Jane Smith", "balance": 500.0}')
echo "Account 2: $account2_response"
account2_id=$(extract_value "$account2_response" "id")
echo "Account 2 ID: $account2_id"
echo ""

echo "4. Getting Account 1 details..."
account1_details=$(make_request "GET" "$BASE_URL/api/v1/accounts/$account1_id")
echo "Account 1 Details: $account1_details"
echo ""

echo "5. Depositing $200 to Account 1..."
deposit_response=$(make_request "POST" "$BASE_URL/api/v1/accounts/$account1_id/deposit" '{"amount": 200.0}')
echo "After Deposit: $deposit_response"
echo ""

echo "6. Withdrawing $100 from Account 1..."
withdraw_response=$(make_request "POST" "$BASE_URL/api/v1/accounts/$account1_id/withdraw" '{"amount": 100.0}')
echo "After Withdrawal: $withdraw_response"
echo ""

echo "7. Transferring $150 from Account 1 to Account 2..."
transfer_response=$(make_request "POST" "$BASE_URL/api/v1/accounts/$account1_id/transfer" "{\"to_id\": \"$account2_id\", \"amount\": 150.0}")
echo "After Transfer: $transfer_response"
echo ""

echo "8. Getting Account 1 transaction history..."
transactions1=$(make_request "GET" "$BASE_URL/api/v1/accounts/$account1_id/transactions")
echo "Account 1 Transactions: $transactions1"
echo ""

echo "9. Getting Account 2 transaction history..."
transactions2=$(make_request "GET" "$BASE_URL/api/v1/accounts/$account2_id/transactions")
echo "Account 2 Transactions: $transactions2"
echo ""

echo "10. Getting all accounts..."
all_accounts=$(make_request "GET" "$BASE_URL/api/v1/accounts")
echo "All Accounts: $all_accounts"
echo ""

echo "11. Testing error cases..."
echo "   - Trying to withdraw more than balance:"
error_response=$(make_request "POST" "$BASE_URL/api/v1/accounts/$account1_id/withdraw" '{"amount": 10000.0}')
echo "   Error: $error_response"
echo ""

echo "   - Trying to create account with negative balance:"
error_response=$(make_request "POST" "$BASE_URL/api/v1/accounts" '{"name": "Bad Account", "balance": -100.0}')
echo "   Error: $error_response"
echo ""

echo "✅ API Test Complete!"
echo ""
echo "To run this test:"
echo "1. Start the server: go run main.go"
echo "2. Run this script: ./test_api.sh"
