# Sapphire Contract API

A Go HTTP API that sits in front of Sapphire DAO's payment smart contracts on Base. It lets applications create and manage invoices without talking to the blockchain directly.

Through it, clients can:

- create invoices and read their status
- release, cancel or refund payments
- open and resolve disputes
- attach notes to an invoice
- look up exchange rates

The API signs and sends the contract transactions, watches the chain for events, and notifies the intermediated platform through callbacks.

Platform fees are handled by a separate [fee-receiver service](services/fee-receiver/README.md), which the API calls over gRPC.

Contract addresses and network settings live in [`config.yaml`](config.yaml), with one section per network (`local`, `testnet`, `mainnet`).

## Authentication

Users sign in with their wallet (Sign-In with Ethereum) to use the notes endpoints.

```mermaid
sequenceDiagram
    participant U as User
    participant API as API

    U->>API: 1. Ask for a nonce
    API-->>U: nonce
    U->>U: 2. Sign a message with the nonce in their wallet
    U->>API: 3. Send the signed message
    API->>API: 4. Check the signature
    API-->>U: 5. Session token
    U->>API: 6. Use the notes endpoints with the token
```

## Fee receivers

A fee receiver is a one-time address that collects the platform's fee on an invoice payment.

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API
    participant FR as fee-receiver service
    participant BC as Blockchain

    C->>API: 1. POST /v1/fee-receivers (invoiceId)
    API->>BC: 2. Check the invoice can take fee receivers
    API->>FR: 3. Ask for fee receivers
    FR->>FR: 4. Create one-time addresses and sign them
    FR-->>API: addresses + signature
    API-->>C: 5. addresses + signature
    FR->>BC: 6. In the background: set up the addresses so fees can be swept
    C->>BC: 7. Pay the invoice, passing the addresses + signature
```
