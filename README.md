# Loan Engine

Submission for the Amartha engineering assignment **Problem 3**

## Getting started


### 1. Configure
```
cp .env.example .env
```

### 2. Start dependencies
```
docker compose up -d
```

### 3. Apply schema
```
make migrate
```

### 4. Run the API
```
make run
```


Run the tests:

```bash
go test ./...
```

Regenerate mocks after changing an interface:

```bash
make mockgen
```


## API

Postman collection could be found at
[`amartha-solution.postman_collection.json`](amartha-solution.postman_collection.json)

### Loans

| Method | Path | Purpose | Guard |
|--------|------|---------|-------|
| `POST` | `/loans/simulate` | Preview interest & repayment for a loan | borrower |
| `POST` | `/loans` | Propose a new loan → `proposed` | borrower · **idempotent** |
| `GET`  | `/loans/:id` | Read a loan's current status | public |
| `POST` | `/loans/approve` | Attach proof & approve → `approved` | staff |
| `POST` | `/loans/disburse` | Attach signed agreement → `disbursed` | staff |

### Lending

| Method | Path | Purpose | Guard |
|--------|------|---------|-------|
| `POST` | `/lends/simulate` | Preview an investor's profit & ROI | investor |
| `POST` | `/lends` | Place an investment (auto-invests loan when full) | investor · **idempotent** |

### Users & agreements

| Method | Path | Purpose |
|--------|------|---------|
| `POST` | `/users` | Create a user (borrower / investor / staff) |
| `GET`  | `/users/:id` | Fetch a user |
| `GET`  | `/agreements/loans/:loanID/investors/:investorID` | Download an investor's agreement PDF |

> **Idempotent** endpoints require an `X-Idempotency-Key` header. Replaying the same
> key returns the original result instead of performing the action twice.


## Loan State

| State | Meaning | Entry requirements |
|-------|---------|--------------------|
| `proposed` | Initial state on creation | borrower id, principal, rate |
| `approved` | A field validator visited the borrower | proof photo, validator staff id, approval date |
| `invested` | Fully funded by one or more investors | total invested `==` principal amount |
| `disbursed` | Money handed to the borrower | signed agreement on pdf, staff id, disbursement date |


The lifecycle is enforced in one place [`entity.Status.CanTransitionTo`](internal/entity/status.go) so a backward or skipped transition is impossible by construction.

---

## Assumptions

- **ROI** is provided per loan and drives investor profit; **rate** drives borrower interest.
- Reading loan status is a **public** operation; only state *transitions* are role-guarded.
- Approval and disbursement must be performed by the same staff member.
- `Mail.Send()` is a stub that prints the mail content; swap it for a real SMTP client to extend the use case.
- Email delivery of the investor agreement follows an at-least-once delivery guarantee.
- Agreement letters are generated per investor; the loan's `agreement_letter_link` stores the base link (`/v1/agreements/loans/{id}`), set when the loan becomes invested.


## Technical Design
More detail for technical diagrams can be read on
[`DESIGN.md`](DESIGN.md)