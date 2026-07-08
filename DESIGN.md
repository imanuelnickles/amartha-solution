# Requirements
- a strictly forward-only lifecycle
- proposed : has a initial proposed date, rate, principal amount
- approved : staff manually approved by upload picture proof, staff_id, date of approval
- invested : loan can have multiple investors
- total of invested amount can not be bigger than the loan principal amount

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