# LBK Points Management System - Database Documentation

## 📊 Entity Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ TRANSFERS_FROM : "sends"
    USERS ||--o{ TRANSFERS_TO : "receives"
    USERS ||--o{ POINT_LEDGER : "has"
    TRANSFERS ||--o{ POINT_LEDGER : "creates"

    USERS {
        integer id PK "Primary Key, Auto Increment"
        string firstName "User's first name, NOT NULL"
        string lastName "User's last name, NOT NULL"
        string phone "Phone number, UNIQUE, NOT NULL"
        string email "Email address, UNIQUE, NOT NULL"
        datetime membershipDate "Member registration date, NOT NULL"
        string membershipLevel "Bronze|Silver|Gold|Platinum, NOT NULL"
        integer points "Current point balance, DEFAULT 0"
        string memberID "Unique member identifier, UNIQUE, NOT NULL"
        datetime createdAt "Record creation timestamp"
        datetime updatedAt "Last update timestamp"
    }

    TRANSFERS {
        integer id PK "Primary Key, Auto Increment"
        integer fromUserId FK "Sender user ID, NOT NULL"
        integer toUserId FK "Receiver user ID, NOT NULL"
        integer amount "Transfer amount, CHECK amount > 0"
        string status "pending|processing|completed|failed|cancelled|reversed"
        string note "Optional transfer note, MAX 512 chars"
        string idempotencyKey "Unique key for idempotency, UNIQUE, NOT NULL"
        datetime createdAt "Transfer creation timestamp"
        datetime updatedAt "Last status update timestamp"
        datetime completedAt "Completion timestamp, NULLABLE"
        string failReason "Failure reason if status is failed, NULLABLE"
    }

    POINT_LEDGER {
        integer id PK "Primary Key, Auto Increment"
        integer userId FK "User ID, NOT NULL"
        integer change "Point change amount (+/-), NOT NULL"
        integer balanceAfter "Balance after this transaction, NOT NULL"
        string eventType "transfer_out|transfer_in|adjust|earn|redeem"
        integer transferId FK "Related transfer ID, NULLABLE"
        string reference "External reference, NULLABLE"
        string metadata "JSON metadata, NULLABLE"
        datetime createdAt "Transaction timestamp"
    }
```

## 🗃️ Table Details

### 📋 users
**Purpose**: Store user account information and membership details

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | INTEGER | PRIMARY KEY, AUTOINCREMENT | Unique user identifier |
| `firstName` | TEXT | NOT NULL | User's first name |
| `lastName` | TEXT | NOT NULL | User's last name |
| `phone` | TEXT | UNIQUE, NOT NULL | Phone number for contact |
| `email` | TEXT | UNIQUE, NOT NULL | Email address for login |
| `membershipDate` | TEXT | NOT NULL | ISO datetime of membership start |
| `membershipLevel` | TEXT | NOT NULL, CHECK IN ('Bronze','Silver','Gold','Platinum') | Current membership tier |
| `points` | INTEGER | DEFAULT 0 | Current point balance |
| `memberID` | TEXT | UNIQUE, NOT NULL | System-generated member identifier |
| `createdAt` | TEXT | NOT NULL | Record creation timestamp |
| `updatedAt` | TEXT | NOT NULL | Last modification timestamp |

**Business Rules:**
- Phone and email must be unique across all users
- Member ID is auto-generated with format "LBK" + timestamp
- Points are synchronized with point_ledger for accuracy
- Membership levels determine benefits and privileges

---

### 💸 transfers
**Purpose**: Record point transfer transactions between users

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | INTEGER | PRIMARY KEY, AUTOINCREMENT | Internal transfer ID |
| `from_user_id` | INTEGER | NOT NULL, FK → users(id) | Sender's user ID |
| `to_user_id` | INTEGER | NOT NULL, FK → users(id) | Receiver's user ID |
| `amount` | INTEGER | NOT NULL, CHECK > 0 | Number of points transferred |
| `status` | TEXT | NOT NULL, CHECK IN (statuses) | Current transfer status |
| `note` | TEXT | NULLABLE, MAX 512 chars | Optional transfer description |
| `idempotency_key` | TEXT | UNIQUE, NOT NULL | Prevents duplicate transfers |
| `created_at` | TEXT | NOT NULL | Transfer initiation time |
| `updated_at` | TEXT | NOT NULL | Last status update time |
| `completed_at` | TEXT | NULLABLE | Successful completion time |
| `fail_reason` | TEXT | NULLABLE | Reason for failure if applicable |

**Transfer Status Flow:**
```
pending → processing → completed
                    ↘ failed
                    ↘ cancelled
                    ↘ reversed
```

**Business Rules:**
- Users cannot transfer points to themselves
- Sender must have sufficient balance
- Each transfer is atomic (all-or-nothing)
- Idempotency key prevents duplicate processing

---

### 📖 point_ledger
**Purpose**: Maintain append-only audit trail of all point movements

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | INTEGER | PRIMARY KEY, AUTOINCREMENT | Unique ledger entry ID |
| `user_id` | INTEGER | NOT NULL, FK → users(id) | User affected by this entry |
| `change` | INTEGER | NOT NULL | Point change (+gain, -loss) |
| `balance_after` | INTEGER | NOT NULL | User's balance after this change |
| `event_type` | TEXT | NOT NULL, CHECK IN (types) | Type of point transaction |
| `transfer_id` | INTEGER | NULLABLE, FK → transfers(id) | Related transfer if applicable |
| `reference` | TEXT | NULLABLE | External system reference |
| `metadata` | TEXT | NULLABLE | JSON string with extra data |
| `created_at` | TEXT | NOT NULL | Transaction timestamp |

**Event Types:**
- `transfer_out`: Points sent to another user
- `transfer_in`: Points received from another user  
- `adjust`: Manual adjustment by admin
- `earn`: Points earned through activities
- `redeem`: Points spent on rewards

**Business Rules:**
- Records are never updated or deleted (append-only)
- Balance calculation: SUM(change) WHERE user_id = X
- Each transfer creates exactly 2 ledger entries (sender & receiver)

## 🔗 Relationships

### Foreign Key Constraints

```sql
-- transfers table foreign keys
FOREIGN KEY (from_user_id) REFERENCES users(id)
FOREIGN KEY (to_user_id) REFERENCES users(id)

-- point_ledger table foreign keys  
FOREIGN KEY (user_id) REFERENCES users(id)
FOREIGN KEY (transfer_id) REFERENCES transfers(id)
```

### Relationship Cardinalities

- **Users ↔ Transfers**: One user can have many transfers (as sender or receiver)
- **Users ↔ Point Ledger**: One user can have many ledger entries
- **Transfers ↔ Point Ledger**: One transfer creates multiple ledger entries

## 📈 Database Indexes

### Performance Optimization Indexes

```sql
-- Transfer table indexes for fast lookups
CREATE INDEX IF NOT EXISTS idx_transfers_from ON transfers(from_user_id);
CREATE INDEX IF NOT EXISTS idx_transfers_to ON transfers(to_user_id);
CREATE INDEX IF NOT EXISTS idx_transfers_created ON transfers(created_at);

-- Point ledger indexes for balance calculations and history
CREATE INDEX IF NOT EXISTS idx_ledger_user ON point_ledger(user_id);
CREATE INDEX IF NOT EXISTS idx_ledger_transfer ON point_ledger(transfer_id);
CREATE INDEX IF NOT EXISTS idx_ledger_created ON point_ledger(created_at);
```

### Query Performance Benefits

- **User Transfer History**: Fast retrieval using user ID indexes
- **Balance Calculation**: Optimized SUM queries on user_id
- **Transfer Lookup**: Quick access via idempotency_key
- **Audit Trail**: Efficient time-based queries

## 💡 Data Integrity & Consistency

### Transaction Guarantees

1. **Atomic Transfers**: Each point transfer is wrapped in a database transaction
2. **Balance Consistency**: Point totals in users table match ledger calculations  
3. **Referential Integrity**: Foreign keys prevent orphaned records
4. **Idempotency**: Duplicate transfer prevention via unique keys

### Data Validation

- **Check Constraints**: Ensure valid status values and positive amounts
- **Unique Constraints**: Prevent duplicate emails, phones, and member IDs
- **NOT NULL Constraints**: Ensure required fields are always populated

### Audit & Compliance

- **Complete History**: Point ledger provides full audit trail
- **Immutable Records**: Ledger entries are never modified after creation
- **Timestamp Tracking**: All changes include creation and update times
- **Traceability**: Every point movement links back to its source

## 🔄 Sample Data Flow

### Transfer Process Example

```mermaid
sequenceDiagram
    participant User A
    participant System
    participant Database
    participant User B
    
    User A->>System: Transfer 100 points to User B
    System->>Database: Begin Transaction
    System->>Database: Validate users exist
    System->>Database: Check User A balance >= 100
    System->>Database: Create transfer record (pending)
    System->>Database: Create ledger entry (User A: -100)
    System->>Database: Create ledger entry (User B: +100)
    System->>Database: Update transfer status (completed)
    System->>Database: Update user point balances
    System->>Database: Commit Transaction
    System->>User A: Transfer successful
```

This database design ensures data consistency, auditability, and scalability for the LBK Points Management System.