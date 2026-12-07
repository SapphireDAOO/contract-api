# Sapphire Contract API

A Go HTTP API that sits in front of Sapphire DAO's payment smart contracts on Base Sepolia testnet and Ethereum mainnet. It lets applications create and manage invoices without talking to the blockchain directly.

Through it, clients can:

- create invoices and read their status
- release, cancel or refund payments
- open and resolve disputes
- attach notes to an invoice
- look up exchange rates

The API signs and sends the contract transactions, watches the chain for events, and notifies the intermediated platform through callbacks.

Platform fees are handled by a separate [fee-receiver service](services/fee-receiver/README.md), which the API calls over gRPC.

Contract addresses and network settings live in [`config.yaml`](config.yaml), with one section per network (`local`, `testnet`, `mainnet`).

The intermediate processor relayer, notes relayer, and automator use separate Clef accounts. Set `CLEF_INTERMEDIATE_RELAYER`, `CLEF_NOTES_RELAYER`, and `CLEF_AUTOMATOR` to their addresses, plus `CLEF_ENDPOINT` if Clef is not reachable at the default `http://host.docker.internal:8550`. Empty addresses are placeholders and signing fails until they are configured. Clef must allow these transaction requests for the selected chain.

The fee-receiver service uses `CLEF_FEE_SIGNER` for fee authorization signatures. That address must match the fee signer configured in the payment processor contracts. The EIP-7702 approval sponsor still uses `SPONSOR` until Clef can preserve the authorization list in those transactions.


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

    participant S as Sweeper

    C->>API: 1. POST /v1/fee-receivers (invoiceId)
    API->>BC: 2. Check the invoice can take fee receivers
    API->>FR: 3. Ask for fee receivers
    FR->>FR: 4. EIP-5564: derive a stealth address per receiver
    FR->>FR: 5. EIP-191: Clef fee signer signs the receivers for this invoice
    FR-->>API: addresses + signature
    API-->>C: 6. addresses + signature
    FR->>BC: 7. In the background, EIP-7702 + ERC-7710: one sponsored tx turns<br/>each address into a smart account and approves the Sweeper
    C->>BC: 8. Pay the invoice, passing the addresses + signature
    Note over BC: The contract checks the signature<br/>and sends the fee to the stealth address
    S->>BC: 9. Sweeper pulls the fees using the approval
```

| Standard | Used for |
|---|---|
| EIP-5564 (stealth addresses) | A fresh fee address per invoice that can't be linked to the platform, but only the platform can spend from |
| EIP-191 (signed messages) | Proves to the contract that the platform issued these receivers for this invoice |
| EIP-7702 (code on a normal account) | Turns the stealth address into a smart account without sending it any ETH |
| ERC-7710 (delegations) | Lets the relayer send the `approve(Sweeper, max)` for the stealth address and pay the gas |
