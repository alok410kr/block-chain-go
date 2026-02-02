# Blockchain Implementation in Go

A cryptocurrency-like blockchain built from scratch in Go, implementing core Bitcoin concepts including Proof of Work consensus, UTXO transaction model, and cryptographic wallets.

## Features

- **Proof of Work Mining**: SHA-256 based mining algorithm with configurable difficulty
- **UTXO Transaction Model**: Unspent Transaction Output model preventing double-spending
- **Cryptographic Wallets**: ECDSA (P-256) key pair generation with Base58 address encoding
- **Digital Signatures**: Transaction signing and verification for security
- **Persistent Storage**: BadgerDB key-value store for blockchain data
- **Command Line Interface**: Full-featured CLI for blockchain interaction

## Tech Stack

- **Language**: Go 1.22+
- **Database**: BadgerDB
- **Cryptography**: SHA-256, ECDSA, RIPEMD160
- **Encoding**: Base58, Gob serialization

## Installation

### Prerequisites

- Go 1.22 or higher

### Build

```bash
git clone https://github.com/alok410kr/block-chain-go.git
cd block-chain-go
go mod tidy
go build -o blockchain.exe .
```

## Usage

### Create a Wallet

Generate a new wallet with a unique blockchain address:

```bash
./blockchain.exe createwallet
```

### Initialize Blockchain

Create the blockchain and receive the genesis block reward (100 coins):

```bash
./blockchain.exe createblockchain -address YOUR_ADDRESS
```

### Check Balance

View the balance of any address:

```bash
./blockchain.exe getbalance -address YOUR_ADDRESS
```

### Send Coins

Transfer coins between addresses:

```bash
./blockchain.exe send -from SENDER_ADDRESS -to RECEIVER_ADDRESS -amount 10
```

### List Addresses

Display all wallet addresses:

```bash
./blockchain.exe listaddresses
```

### Print Blockchain

View all blocks in the chain:

```bash
./blockchain.exe printchain
```

## Project Structure

```
.
├── main.go                 # Application entry point
├── blockchain/
│   ├── block.go            # Block structure and serialization
│   ├── blockchain.go       # Chain management and persistence
│   ├── proof.go            # Proof of Work consensus algorithm
│   ├── transaction.go      # Transaction creation and signing
│   └── tx.go               # Transaction inputs and outputs
├── wallet/
│   ├── wallet.go           # Key pair generation and addresses
│   ├── wallets.go          # Wallet storage and management
│   └── utils.go            # Base58 encoding utilities
├── cli/
│   └── cli.go              # Command line interface
└── tmp/
    └── blocks/             # BadgerDB storage (generated)
```

## Technical Details

### Block Structure

Each block contains:
- Hash of the current block
- Hash of the previous block
- List of transactions
- Nonce (proof of work solution)

### Proof of Work

The mining algorithm:
1. Combines block data with a nonce
2. Computes SHA-256 hash
3. Checks if hash is below target difficulty
4. Increments nonce and repeats until valid hash found

### Transaction Model

Uses the UTXO (Unspent Transaction Output) model:
- Inputs reference previous transaction outputs
- Outputs lock coins to recipient's public key hash
- Prevents double-spending by tracking spent outputs

### Wallet Cryptography

Address generation process:
1. Generate ECDSA key pair (P-256 curve)
2. Hash public key with SHA-256
3. Hash result with RIPEMD160
4. Add version byte prefix
5. Calculate checksum (double SHA-256)
6. Encode with Base58

## License

MIT License
