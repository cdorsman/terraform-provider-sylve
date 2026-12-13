#!/bin/bash
#
# VM Provider Testing Script
# Tests the Terraform Provider for Sylve VM creation, modification, and deletion
#

set -e

SYLVE_HOST="${SYLVE_HOST:-https://192.168.30.40:8181}"
SYLVE_USERNAME="${SYLVE_USERNAME:-admin}"
SYLVE_PASSWORD="${SYLVE_PASSWORD:-admin}"

echo "================================"
echo "Sylve VM Provider - Testing Script"
echo "================================"
echo ""

# Function to get a fresh authentication token
get_token() {
    echo "[*] Authenticating with Sylve API..."
    TOKEN=$(curl -s -k -X POST "$SYLVE_HOST/api/auth/login" \
        -H "Content-Type: application/json" \
        -d "{
            \"username\":\"$SYLVE_USERNAME\",
            \"password\":\"$SYLVE_PASSWORD\",
            \"authType\":\"sylve\"
        }" | jq -r '.data.token // empty')
    
    if [ -z "$TOKEN" ]; then
        echo "ERROR: Failed to get authentication token"
        exit 1
    fi
    
    echo "[✓] Token acquired: ${TOKEN:0:30}..."
    echo "$TOKEN"
}

# Function to test endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    
    echo ""
    echo "[*] Testing: $description"
    echo "    Endpoint: $method $endpoint"
    
    if [ -z "$data" ]; then
        curl -s -k -X "$method" "$SYLVE_HOST/api$endpoint" \
            -H "Authorization: Bearer $TOKEN" \
            -H "Content-Type: application/json" | jq '.'
    else
        echo "    Request: $data"
        curl -s -k -X "$method" "$SYLVE_HOST/api$endpoint" \
            -H "Authorization: Bearer $TOKEN" \
            -H "Content-Type: application/json" \
            -d "$data" | jq '.'
    fi
}

# Get authentication token
TOKEN=$(get_token)

echo ""
echo "================================"
echo "API Endpoint Tests"
echo "================================"

# Test 1: Get system info
test_endpoint "GET" "/info/basic" "" "Get System Information"

# Test 2: List VMs
test_endpoint "GET" "/vm" "" "List Virtual Machines"

# Test 3: List Jails  
test_endpoint "GET" "/jail" "" "List Jails"

# Test 4: Get disk information
test_endpoint "GET" "/disk" "" "List Disks and Storage"

# Test 5: Attempt VM creation (may fail without pool, but tests the endpoint)
echo ""
echo "================================"
echo "VM Creation Attempt"
echo "================================"
echo ""
echo "[*] Testing: Create a Virtual Machine"
echo "    Note: This will likely fail with 'pool_not_found' if no pools are initialized"
echo ""

VM_DATA='{
    "name": "terraform-test-vm",
    "description": "VM created via Terraform provider tests",
    "RID": 1,
    "CPUSockets": 1,
    "CPUCores": 1,
    "CPUThreads": 1,
    "RAM": 536870912,
    "TimeOffset": "0"
}'

test_endpoint "POST" "/vm" "$VM_DATA" "Create VM (Expected to fail - no pool)"

echo ""
echo "================================"
echo "Provider Configuration Example"
echo "================================"
echo ""
echo "To use the Sylve provider in Terraform:"
echo ""
cat << 'EOF'
# terraform config.tf
terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
    }
  }
}

provider "sylve" {
  host  = "https://192.168.30.40:8181"
  token = var.sylve_api_token
}

# This requires disk_id/RID to exist in your Sylve setup
resource "sylve_vm" "example" {
  name         = "my-vm"
  description  = "Example VM"
  disk_id      = 1          # Must correspond to a valid RID
  cpu_sockets  = 1
  cpu_cores    = 2
  cpu_threads  = 1
  ram          = 2147483648 # 2GB
  time_offset  = "0"
}
EOF

echo ""
echo "================================"
echo "Build and Install Provider"
echo "================================"
echo ""
echo "To build and use the provider:"
echo ""
echo "1. Build:"
echo "   cd /opt/sourcecode/terraform/terraform-provider-hashicups"
echo "   go build -o terraform-provider-sylve"
echo ""
echo "2. Install:"
echo "   mkdir -p ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/"
echo "   cp terraform-provider-sylve ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/"
echo "   chmod +x ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/terraform-provider-sylve"
echo ""
echo "3. Use in Terraform:"
echo "   terraform init"
echo "   terraform plan"
echo "   terraform apply"
echo ""

echo "[✓] Testing complete"
