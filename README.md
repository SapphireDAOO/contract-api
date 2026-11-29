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
