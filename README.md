# Ledger

A very simple ledger for the Teya take-home

## To Run:

Install Go and make sure it is on the path: https://go.dev/doc/install
- navigate to this folder
- `go run .` to run directly
- `go build .` to build a ledger executable

Simple commands:
- `curl localhost:8080/v1/1` - get balance for AccID 1
- `curl localhost:8080/v1/2` - get balance for AccID 2
- `curl localhost:8080/v1/1/transactions` - see transactions for AccID 1
- `curl -X POST -d "{\"FromAccountID\":\"1\",\"ToAccountID\":\"2\",\"Amount\":\"1.2\"}" localhost:8080/v1/1/transactions` - transfer 1.2 from AccID 1 to AccID 2
- `curl -X POST -d "{\"FromAccountID\":\"5\",\"ToAccountID\":\"2\",\"Amount\":\"1.2\"}" localhost:8080/v1/1/transactions` - fail to transfer as url request id doesn't match json request id
- `curl -X POST -d "{\"FromAccountID\":\"1\",\"ToAccountID\":\"2\",\"Amount\":\"-1.2\"}" localhost:8080/v1/1/transactions` - fail to transfer as you cannot transfer out negative amounts


## Tests
in Ledger folder run
`go test -v ./..`

## Design

I've opted for a three part design, API, service, data. The API level is fairly simple, but does have some logic around rejecting requests that fail basic checks (transfering to same acc, transferring negative amounts, attempting to transfer from someone elses account)
The data store is a simple in-memory dictionary of account to a list of transactions. I've attempted very very basic double entry bookkeeping.
The service is thus very simple:
 1. GetBalance simply sums the transactions for an account
 2. GetTransactions just feeds the list of transactions to the API
 3. CreateTransaction creates a transaction that is positive for the receiving account, and negative for the sending account. This makes summing logic simple.

I've hardcoded locations like the port due to lack of development time.