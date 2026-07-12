# State Machine Diagram
``` mermaid 
stateDiagram-v2
    [*] --> proposed : loan created 
    proposed --> approved : approval by staff 
    approved --> invested : investment == principal
    invested --> disbursed : borrower complete the document needed
    disbursed --> [*]

    note left of invested
        1. auto-transition when total invested equals principal.
        2 . triggers outbox event to send aggrement to investors.
    end note

```

# UML
## Propose Loan

```mermaid

sequenceDiagram
    actor Borrower
    participant H as LoanHandler
    participant UU as UserUsecase
    participant LU as LoanUsecase
    participant TX as Transactor
    participant IR as IdempotencyRepo
    participant LR as LoanRepo

    Borrower->>H: POST /loans
    alt invalid payload
        H-->>Borrower: 400 invalid request payload
    end
    alt missing idempotency key
        H-->>Borrower: 400 X-Idempotency-Key required
    end

    H->>UU: CheckEligibility()
    alt not eligible
        UU-->>H: error
        H-->>Borrower: 403 forbidden
    end

    H->>LU: ProposeLoan()
    LU->>LU: Validate()
    LU->>TX: BeginTxx (with timeout)

    LU->>IR: ReserveKey()
    alt key already reserved
        IR-->>LU: reserved = false
        LU->>IR: GetResponse()
        IR-->>LU: stored loan JSON
        LU->>TX: Rollback
        LU-->>H: existing loan (idempotent)
        H-->>Borrower: 200 loan proposal submitted
    else new request
        IR-->>LU: reserved = true
        LU->>LR: InsertNewLoan
        alt insert fails
            LR-->>LU: error
            LU->>TX: Rollback()
            LU-->>H: error
            H-->>Borrower: 500 failed to propose loan
        else
            LR-->>LU: return loan payload
            LU->>IR: SaveResponse()
            LU->>TX: Commit
            LU-->>H: loan
            H-->>Borrower: 200 loan proposal submitted
        end
    end

```

## Approve Loan

```mermaid

sequenceDiagram
    actor Staff
    participant H as LoanHandler
    participant UU as UserUsecase
    participant LU as LoanUsecase
    participant LR as LoanRepo
    participant S as StorageService

    Staff->>H: POST /loans/approve
    alt invalid payload
        H-->>Staff: 400 invalid request payload
    end
    alt invalid date format
        H-->>Staff: 400 invalid date, expected YYYY-MM-DD
    end

    H->>UU: CheckEligibility()
    alt not eligible
        UU-->>H: error
        H-->>Staff: 403 forbidden
    end

    H->>LU: ApproveProposedLoan()
    LU->>LU: Validate()

    LU->>LR: GetLoanByID()
    alt loan not found
        LR-->>LU: error
        LU-->>H: error
        H-->>Staff: 500 failed to approve loan
    end
    LR-->>LU: loan

    LU->>LU: CanTransitionTo()
    alt invalid transition
        LU-->>H: error (status must be forward-only)
        H-->>Staff: 500 failed to approve loan
    end

    LU->>LU: readAndValidateFile (jpg/png)
    alt unsupported file type
        LU-->>H: error
        H-->>Staff: 500 failed to approve loan
    end

    LU->>S: UploadImage()
    alt upload fails
        S-->>LU: error
        LU-->>H: error
        H-->>Staff: 500 failed to approve loan
    end
    S-->>LU: ok

    LU->>LR: UpdateLoanApprovalProof
    alt update fails
        LR-->>LU: error
        LU-->>H: error
        H-->>Staff: 500 failed to approve loan
    else
        LR-->>LU: ok
        LU-->>H: return nil
        H-->>Staff: 200 loan approved successfully
    end

```

## Lend

```mermaid

sequenceDiagram
    actor Investor
    participant H as LendHandler
    participant UU as UserUsecase
    participant LU as LendUsecase
    participant TX as Transactor
    participant IR as IdempotencyRepo
    participant LR as LoanRepo
    participant LDR as LendRepo
    participant OR as OutboxRepo

    Investor->>H: POST /lend
    alt invalid payload
        H-->>Investor: 400 Invalid request payload
    end
    alt missing idempotency key
        H-->>Investor: 400 X-Idempotency-Key required
    end

    H->>UU: CheckEligibility()
    alt not eligible
        UU-->>H: error
        H-->>Investor: 403 forbidden
    end

    H->>LU: Lend()
    LU->>LU: validate amount & idempotency key
    LU->>TX: BeginTxx (with timeout)

    LU->>IR: ReserveKey()
    alt key already reserved
        IR-->>LU: reserved = false
        LU->>IR: GetResponse()
        IR-->>LU: stored lend JSON
        LU->>TX: Rollback
        LU-->>H: existing lend (idempotent)
        H-->>Investor: 200 investment submitted
    else new request
        IR-->>LU: reserved = true
        LU->>LR: GetLoanByIDForUpdate() (row lock)
        alt loan not approved
            LU->>TX: Rollback
            LU-->>H: error
            H-->>Investor: 500 Failed to process lend
        end

        LU->>LDR: SumInvestedByLoanID()
        alt totalInvested > loan principal
            LU->>TX: Rollback
            LU-->>H: error
            H-->>Investor: 500 Failed to process lend
        end

        LU->>LDR: InsertInvest(lend)

        alt totalInvested == loan principal
            LU->>LR: UpdateLoanInvested()
            LU->>LDR: GetInvestorsByLoanID()
            LU->>OR: InsertOutboxEvents()
        end

        LU->>IR: SaveResponse()
        LU->>TX: Commit
        LU-->>H: lend
        H-->>Investor: 200 investment submitted
    end

```

## Disburse Loan

```mermaid

sequenceDiagram
    actor Staff
    participant H as LoanHandler
    participant UU as UserUsecase
    participant LU as LoanUsecase
    participant LR as LoanRepo
    participant S as StorageService

    Staff->>H: POST /loans/disburse
    alt invalid payload
        H-->>Staff: 400 invalid request payload
    end
    alt invalid disbursement_date format
        H-->>Staff: 400 invalid disbursement_date, expected YYYY-MM-DD
    end

    H->>UU: CheckEligibility()
    alt not eligible
        UU-->>H: error
        H-->>Staff: 403 forbidden
    end

    H->>LU: DisburseInvestedLoan()
    LU->>LU: Validate()

    LU->>LR: GetLoanByID()
    alt loan not found
        LR-->>LU: error
        LU-->>H: error
        H-->>Staff: 500 failed to disburse loan
    end
    LR-->>LU: loan

    LU->>LU: validate stff id
    alt staff mismatch
        LU-->>H: error
        H-->>Staff: 500 failed to disburse loan
    end

    LU->>LU: CanTransitionTo()
    alt invalid transition
        LU-->>H: error
        H-->>Staff: 500 failed to disburse loan
    end

    LU->>LU: readAndValidateFile (jpg/png/pdf)
    alt unsupported file type
        LU-->>H: error
        H-->>Staff: 500 failed to disburse loan
    end

    LU->>S: UploadImage()
    alt upload fails
        S-->>LU: error
        LU-->>H: error
        H-->>Staff: 500 failed to disburse loan
    end
    S-->>LU: ok

    LU->>LR: UpdateLoanDisbursement
    alt update fails
        LR-->>LU: error
        LU-->>H: error
        H-->>Staff: 500 failed to disburse loan
    else
        LR-->>LU: ok
        LU-->>H: return nil
        H-->>Staff: 200 loan disbursed successfully
    end

```