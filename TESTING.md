# Testing Guide - Broadcast Cross-Chain System

This document provides a comprehensive guide for testing the broadcast-mode cross-chain interoperability system.

## Table of Contents
1. [Environment Setup](#environment-setup)
2. [Quick Test (Demo Mode)](#quick-test-demo-mode)
3. [Manual Component Testing](#manual-component-testing)
4. [API Testing](#api-testing)
5. [End-to-End Testing](#end-to-end-testing)
6. [Troubleshooting](#troubleshooting)

---

## Environment Setup

### Prerequisites
- Go 1.21 or higher
- Git
- curl or Postman (for API testing)

### Installation

1. **Navigate to project directory**:
   ```bash
   cd /home/xwk/cross-chain/CIPS-Gemini/boradcast-cross
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Verify Go modules**:
   ```bash
   go mod verify
   ```

---

## Quick Test (Demo Mode)

The fastest way to verify the entire system is working correctly.

### Run Demo Program

```bash
go run demo/main.go
```

### Expected Output

The demo will execute the following steps in sequence:

#### Step 1: Broadcaster Startup
```
[INFO] Demo: Step 1: Starting Broadcaster...
[SUCCESS] Broadcaster: Starting broadcaster at 127.0.0.1:38088
```

#### Step 2: Configure 6 Blockchains
```
[INFO] Demo: Step 2: Configuring 6 blockchains...
```

#### Step 3: Start 6 Gateways
```
[INFO] Demo: Step 3: Starting 6 Gateways...
[INFO] Ethereum: Chain ID 12018: Starting gateway server at 127.0.0.1:9081
[SUCCESS] Ethereum: Chain ID 12018: Gateway server started successfully
[INFO] Ethereum: Chain ID 12018: Attempting to register with broadcaster at 127.0.0.1:38088
[SUCCESS] Ethereum: Chain ID 12018: Successfully registered to broadcaster, Total gateways: 1
[INFO] Ethereum: Chain ID 12018: Starting chain event monitor...
```
(Similar output for ChainMaker, Bubi, H2Chain, Fabric, FISCO-BCOS)

#### Step 4: Issue Assets
```
[INFO] Demo: Step 4: Issuing Asset X on all 6 chains...
[SUCCESS] Ethereum: Issued 10000 AssetX to 0x1000000000000000000000000000000000000001
```
(Similar output for all 6 chains)

#### Step 5: Execute Cross-Chain Transfers
```
[INFO] Demo: Step 5: Executing cross-chain transfers...

Demo Scenario: Each chain transfers 100 AssetX to the next chain
  Chain 1 (Ethereum) → Chain 2 (ChainMaker)
  Chain 2 (ChainMaker) → Chain 3 (Bubi)
  Chain 3 (Bubi) → Chain 4 (H2Chain)
  Chain 4 (H2Chain) → Chain 5 (Fabric)
  Chain 5 (Fabric) → Chain 6 (FISCO-BCOS)
  Chain 6 (FISCO-BCOS) → Chain 1 (Ethereum)

[INFO] Demo: Transferring from Ethereum to ChainMaker...
[INFO] Ethereum: Chain ID 12018: Lock event detected, Asset: AssetX, Amount: 100, Target Chain ID: 13018
[INFO] Ethereum: Chain ID 12018: Sending cross-chain message to broadcaster for Chain ID 13018
[INFO] Broadcaster: Received broadcast request: Chain ID 12018 → Chain ID 13018, Asset: AssetX, Amount: 100
[INFO] Broadcaster: Routing message: Ethereum (Chain ID: 12018) → ChainMaker (Chain ID: 13018) at 127.0.0.1:9082
[SUCCESS] Broadcaster: Message successfully delivered to Chain ID 13018 (ChainMaker)
[INFO] ChainMaker: Chain ID 13018: Received cross-chain message from Chain ID 12018, Asset: AssetX, Amount: 100
[SUCCESS] ChainMaker: Chain ID 13018: Cross-chain transfer completed: 100 AssetX to 0x2..., tx: abc123...
```
(Similar output for all transfers)

#### Step 6: Final Balances
```
[INFO] Demo: Step 6: Final balances on all chains...

========== Chain: Ethereum (ID: 12018) ==========
Asset: AssetX
  Total Issued: 10000
  Locked Amount: 100
  Available: 9900
  Owner: 0x1000000000000000000000000000000000000001, Balance: 10000
```
(Similar output for all 6 chains)

#### Summary
```
===========================================
  Demo Summary
===========================================
Total Gateways Registered: 6
Total Cross-Chain Transfers: 6

✅ Broadcast cross-chain demo completed successfully!
===========================================
```

### Verification Checklist

- [ ] Broadcaster starts on port 38088
- [ ] All 6 gateways start successfully (ports 9081-9086)
- [ ] All 6 gateways register with correct Chain IDs (12018-17018)
- [ ] Assets are issued on all chains
- [ ] All 6 cross-chain transfers complete successfully
- [ ] Chain IDs appear in log outputs
- [ ] Final balances are correct

---

## Manual Component Testing

Test individual components separately.

### 1. Test Broadcaster Only

Start the broadcaster independently:

```bash
go run broadcaster/main.go
```

**Expected Output**:
```
[SUCCESS] Broadcaster: Starting broadcaster at 127.0.0.1:38088
```

**Verify**:
- Broadcaster is listening on port 38088
- Health endpoint responds:
  ```bash
  curl http://127.0.0.1:38088/health
  ```
  Expected: `{"gateway_count":0,"status":"healthy","timestamp":"..."}`

### 2. Test Gateway Registration

With the broadcaster running, test gateway registration manually:

```bash
curl -X POST http://127.0.0.1:38088/register \
  -H "Content-Type: application/json" \
  -d '{
    "chain_id": 12018,
    "chain_name": "Ethereum",
    "address": "127.0.0.1:9081"
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "message": "Registration successful",
  "gateway_count": 1
}
```

**Check Broadcaster Logs**:
```
[INFO] Broadcaster: Processing registration request for Chain ID: 12018 (Ethereum) from 127.0.0.1:9081
[SUCCESS] Broadcaster: New gateway registered: Ethereum (Chain ID: 12018) at 127.0.0.1:9081, Total gateways: 1
```

### 3. View Registered Gateways

```bash
curl http://127.0.0.1:38088/gateways
```

**Expected Response**:
```json
{
  "count": 1,
  "gateways": [
    {
      "chain_id": 12018,
      "chain_name": "Ethereum",
      "address": "127.0.0.1:9081",
      "status": "active",
      "register_time": "2025-12-02T10:00:00Z",
      "last_heartbeat": "2025-12-02T10:00:00Z"
    }
  ]
}
```

---

## API Testing

### Broadcaster Endpoints

#### 1. Health Check
```bash
curl http://127.0.0.1:38088/health
```

#### 2. Register Gateway
```bash
curl -X POST http://127.0.0.1:38088/register \
  -H "Content-Type: application/json" \
  -d '{
    "chain_id": 13018,
    "chain_name": "ChainMaker",
    "address": "127.0.0.1:9082"
  }'
```

#### 3. List Gateways
```bash
curl http://127.0.0.1:38088/gateways
```

#### 4. Broadcast Message (requires gateways running)
```bash
curl -X POST http://127.0.0.1:38088/broadcast \
  -H "Content-Type: application/json" \
  -d '{
    "target_chain_id": 13018,
    "message": {
      "message_id": "test-msg-001",
      "source_chain_id": 12018,
      "target_chain_id": 13018,
      "asset_type": "AssetX",
      "amount": 100,
      "sender": "0x1000000000000000000000000000000000000001",
      "receiver": "0x2000000000000000000000000000000000000001",
      "tx_hash": "0xabc123...",
      "timestamp": "2025-12-02T10:00:00Z"
    }
  }'
```

### Gateway Endpoints

#### 1. Health Check (Ethereum Gateway)
```bash
curl http://127.0.0.1:9081/health
```

**Expected**:
```json
{
  "status": "healthy",
  "chain_id": 12018,
  "chain_name": "Ethereum",
  "timestamp": "2025-12-02T10:00:00Z"
}
```

#### 2. Query Balance
```bash
curl http://127.0.0.1:9081/balance/AssetX/0x1000000000000000000000000000000000000001
```

---

## End-to-End Testing

Complete workflow test with all components.

### Test Scenario: Cross-Chain Asset Transfer

**Objective**: Transfer 100 AssetX from Ethereum (12018) to ChainMaker (13018)

#### Step 1: Start Broadcaster
```bash
go run broadcaster/main.go &
```
Wait 1 second for startup.

#### Step 2: Start Ethereum Gateway
Need to create a test program or use the demo.

#### Step 3: Start ChainMaker Gateway
Need to create a test program or use the demo.

#### Step 4: Verify Registration
```bash
curl http://127.0.0.1:38088/gateways | jq
```
Should show 2 gateways registered.

#### Step 5: Execute Transfer
Run demo or trigger transfer via gateway API.

#### Step 6: Verify Logs
Check for:
- Lock event on source chain (Ethereum)
- Broadcast request received
- Message routing log
- Message delivery success
- Unlock on target chain (ChainMaker)
- Transfer completion

---

## Troubleshooting

### Issue: Broadcaster won't start

**Symptoms**: Error "address already in use"

**Solution**:
```bash
# Check if port 38088 is in use
lsof -i :38088

# Kill the process if needed
kill -9 <PID>
```

### Issue: Gateway registration fails

**Symptoms**: "connection refused" error

**Possible Causes**:
1. Broadcaster not running
2. Incorrect broadcaster address
3. Firewall blocking connection

**Solution**:
```bash
# Verify broadcaster is running
curl http://127.0.0.1:38088/health

# Check broadcaster logs for errors
```

### Issue: Cross-chain transfer not completing

**Symptoms**: Message sent but not received

**Debug Steps**:
1. Check broadcaster logs for routing information
2. Verify target gateway is registered:
   ```bash
   curl http://127.0.0.1:38088/gateways
   ```
3. Check target gateway is running:
   ```bash
   curl http://127.0.0.1:9082/health
   ```
4. Look for Chain ID in logs to trace message flow

### Issue: Incorrect Chain IDs

**Symptoms**: Gateway registered with wrong Chain ID

**Solution**:
- Check `config/chains.yaml` for correct Chain IDs
- Verify demo code uses correct Chain IDs
- Expected Chain IDs: 12018, 13018, 14018, 15018, 16018, 17018

### Issue: Port conflicts

**Symptoms**: "bind: address already in use"

**Solution**:
```bash
# Check all gateway ports
for port in 9081 9082 9083 9084 9085 9086 38088; do
  echo "Port $port:"
  lsof -i :$port
done

# Kill processes if needed
```

### Viewing Detailed Logs

All key operations now include Chain IDs in logs. Look for patterns like:

```
[INFO] Broadcaster: Received broadcast request: Chain ID 12018 → Chain ID 13018, Asset: AssetX, Amount: 100
[INFO] Ethereum: Chain ID 12018: Sending cross-chain message to broadcaster for Chain ID 13018
[SUCCESS] ChainMaker: Chain ID 13018: Cross-chain transfer completed: 100 AssetX to 0x2..., tx: abc123...
```

---

## Test Checklist

### Basic Functionality
- [ ] Broadcaster starts on port 38088
- [ ] All 6 gateways start on correct ports (9081-9086)
- [ ] Gateways register with correct Chain IDs (12018-17018)
- [ ] Gateway list API returns all registered gateways
- [ ] Health checks pass for all components

### Cross-Chain Operations
- [ ] Asset issuance works on all chains
- [ ] Lock operation triggers event
- [ ] Event is detected by gateway monitor
- [ ] Message is sent to broadcaster
- [ ] Broadcaster routes message to correct target
- [ ] Target gateway receives message
- [ ] Unlock operation completes
- [ ] Balance updates correctly

### Logging
- [ ] Chain IDs appear in all relevant logs
- [ ] Registration logs show Chain ID
- [ ] Broadcast logs show source and target Chain IDs
- [ ] Gateway logs include Chain ID
- [ ] Error logs include Chain ID for debugging

### System Integration
- [ ] All 6 transfers complete in demo
- [ ] Final balances are correct
- [ ] No errors in logs
- [ ] System handles concurrent transfers
- [ ] Gateway re-registration works

---

## Performance Testing (Optional)

### Concurrent Transfers

Test multiple simultaneous cross-chain transfers:

1. Modify demo to execute transfers in parallel
2. Monitor broadcaster logs for concurrent handling
3. Verify all transfers complete successfully
4. Check for race conditions or errors

### Load Testing

Test with higher volume:

1. Increase number of transfers in demo
2. Monitor system resource usage
3. Check for performance degradation
4. Verify all messages are processed

---

## Conclusion

This testing guide covers:
- ✅ Quick validation with demo mode
- ✅ Component-level testing
- ✅ API endpoint testing
- ✅ End-to-end workflow verification
- ✅ Common troubleshooting scenarios

For issues not covered here, check the logs with attention to Chain IDs to trace message flow through the system.
