# Technical Decisions and Trade-offs

This document outlines key technical decisions made during development, assumptions about unclear requirements, and considerations for future improvements.

## Table of Contents
- [Architecture Decisions](#architecture-decisions)
- [Technology Choices](#technology-choices)
- [Data Model Decisions](#data-model-decisions)
- [Recurring Appointments](#recurring-appointments)
- [Conflict Handling](#conflict-handling)
- [Concurrent Access](#concurrent-access)
- [Scalability Considerations](#scalability-considerations)
- [Questions for Stakeholders](#questions-for-stakeholders)
- [Future Improvements](#future-improvements)

---

## Architecture Decisions

### Clean Architecture with Layered Design

**Decision:** Implemented a clean architecture with three main layers:
- API Layer (`api/`): HTTP/gRPC handlers
- Domain Layer (`internal/`): Business logic
- Data Layer (`db/sqlc/`): Database operations

**Rationale:**
- Separation of concerns makes the codebase maintainable
- Domain logic is isolated from infrastructure
- Easy to test each layer independently

**Trade-offs:**
- More boilerplate code compared to a monolithic structure
- Slightly more complex to trace request flow

### Dependency Injection

**Decision:** Use constructor-based dependency injection for all handlers.

**Rationale:**
- Makes dependencies explicit
- Enables easy mocking in tests
- Facilitates testing with mock implementations

---

## Technology Choices

### ConnectRPC over Standard gRPC

**Decision:** Used ConnectRPC instead of standard gRPC with a separate HTTP gateway.

**Rationale:**
- ConnectRPC provides native HTTP/JSON support alongside gRPC
- Single server handles both protocols
- Simpler deployment without separate gateway service
- Good browser/client compatibility

**Trade-offs:**
- Less ecosystem support compared to standard gRPC
- Documentation is more limited

### PostgreSQL with SQLC

**Decision:** Used PostgreSQL with SQLC for type-safe database queries.

**Rationale:**
- SQLC generates type-safe Go code from SQL queries
- Compile-time query validation
- Raw SQL gives full control over query optimization
- PostgreSQL provides robust transaction support

**Trade-offs:**
- Schema changes require regeneration
- Less abstraction than ORMs

### Redis for Caching

**Decision:** Use Redis for caching user sessions, calendar data, and appointment data.

**Rationale:**
- Reduces database load for frequently accessed data
- Fast in-memory operations
- Atomic operations for concurrent access handling

**Trade-offs:**
- Additional infrastructure complexity
- Cache invalidation can be tricky

---

## Data Model Decisions

### Appointment Model

```go
type Appointment struct {
    ID          int64
    CalendarID  int64
    BookerID    int64
    Title       string
    StartTime   int32   // Minutes from midnight (e.g., 540 = 9:00 AM)
    StopTime    int32   // Minutes from midnight
    Days        []int32 // Days of week (0=Sun, 6=Sat)
    Months      []int32 // Months (1-12)
    Recurrence  string  // "none", "weekly", "monthly"
    LiveAt      time.Time
    ExpireAt    time.Time
}
```

**Decision:** Store time as minutes from midnight rather than specific datetime.

**Rationale:**
- Recurring appointments represent time patterns, not specific moments
- Enables efficient slot calculation using cron-like expressions
- Simplifies conflict detection for recurring events

**Trade-offs:**
- Requires conversion for specific date queries
- Loses timezone information (assumes calendar's timezone)

### Calendar Model

```go
type Calendar struct {
    ID           int64
    OwnerID      int64
    Title        string
    SlotDuration int32   // Duration in minutes (e.g., 30)
    StartTime    int32   // Daily start time (minutes from midnight)
    StopTime     int32   // Daily stop time
    WeekDays     []int32 // Available days
    LiveAt       time.Time
    ExpireAt     time.Time
    AllowOverlap bool
}
```

**Decision:** Calendar defines availability windows, not specific slots.

**Rationale:**
- Calendars represent recurring availability patterns
- Appointments are instances within those patterns
- Slot duration determines minimum booking unit

---

## Recurring Appointments

### Implementation Approach

**Decision:** Implemented a cron-spec-based recurrence system.

**How It Works:**
1. Each appointment has a recurrence type: `none`, `weekly`, or `monthly`
2. `Days` field specifies which days (for weekly: 0-6, for monthly: 1-31)
3. `Months` field specifies which months (for yearly patterns)
4. Time range (`LiveAt` to `ExpireAt`) defines validity window
5. Slot generation uses `GetOccurrences()` to calculate available times

**Rationale:**
- Cron-like specs are well-understood and predictable
- Efficient conflict detection using spec comparison
- Supports complex patterns with simple configuration

**Trade-offs:**
- Limited to patterns expressible as cron specs
- Complex edge cases (leap years, month ends) need handling

### Code Example

```go
// Weekly appointment every Monday at 9:00 AM
appointment := Appointment{
    StartTime:  540,  // 9:00 AM
    StopTime:   600,  // 10:00 AM
    Days:       []int32{1},      // Monday
    Recurrence: "weekly",
    LiveAt:     time.Now().Add(24 * time.Hour),
    ExpireAt:   time.Now().Add(30 * 24 * time.Hour),
}
```

---

## Conflict Handling

### Definition of Conflict

**Assumption:** A conflict occurs when two appointments on the same calendar would result in overlapping time slots for the same user during the same time window.

**Implementation:**
1. When creating/updating an appointment, query all appointments for the calendar
2. Convert each to a cron spec
3. Use `GetOccurrenceOverlaps()` to detect overlapping time slots
4. Reject the operation if overlaps are detected (unless `AllowOverlap` is true)

**Key Consideration:** The calendar owner can enable `AllowOverlap` to permit overlapping bookings (useful for group events).

**Trade-offs:**
- Requires loading all appointments for validation (could be slow for large calendars)
- Conflict detection is O(n) where n = number of existing appointments

---

## Concurrent Access

### Approach: Database Transactions with Redis Caching

**Decision:** Use PostgreSQL transactions for write operations and Redis for read caching.

**Implementation:**
1. **Writes:** All create/update/delete operations use database transactions
2. **Reads:** Frequently accessed data (calendars, appointments) cached in Redis
3. **Cache Invalidation:** Keys are invalidated on write operations

**Rationale:**
- PostgreSQL transactions ensure ACID compliance
- Redis caching improves read performance
- Suitable for read-heavy workloads (typical for scheduling apps)

**Trade-offs:**
- Eventual consistency between cache and database
- Cache invalidation complexity

### Alternative Considered: Optimistic Locking

**Decision:** Rejected optimistic locking due to:
- Higher retry rate under contention
- Poor user experience for appointment booking failures

---

## Scalability Considerations

### Current Implementation

The current implementation is designed for single-instance deployment:
- In-memory caching only (Redis)
- No distributed transaction coordination
- No message queue for async processing

### Changes Needed for Multi-Instance

If scaling across multiple instances, consider:

1. **Distributed Cache:** Already using Redis (no change needed)

2. **Session Affinity:** Not required (stateless JWT auth)

3. **Database Connection Pooling:**
   ```go
   // Increase connection pool settings
   db.SetMaxOpenConns(25)
   db.SetMaxIdleConns(25)
   ```

4. **Rate Limiting:** Add rate limiting per user/IP

5. **Background Jobs:** Move conflict detection and notifications to background workers (e.g., using asynq or similar)

6. **Read Replicas:** Use read replicas for calendar/appointment queries

---

## Questions for Stakeholders

### Unclear Requirements

1. **Timezone Handling**
   - **Question:** Should calendars store timezone information, or assume all times are in a single timezone?
   - **Assumption:** Times are stored without timezone; client handles timezone conversion.
   - **Impact:** Users in different timezones may see incorrect times without client-side handling.

2. **Recurring Appointment End Conditions**
   - **Question:** Should recurring appointments end after a specific number of occurrences or only by date?
   - **Assumption:** Only date-based expiration is supported.
   - **Impact:** Cannot create "every Monday for 10 weeks" patterns directly.

3. **Overlap Permissions**
   - **Question:** Should `AllowOverlap` be a calendar-level setting or appointment-level?
   - **Assumption:** Calendar-level setting.
   - **Impact:** All appointments on a calendar either can or cannot overlap.

4. **Notification Requirements**
   - **Question:** Are notifications (email, SMS) required?
   - **Assumption:** Not in scope for this implementation.
   - **Impact:** No notification system implemented.

5. **User Roles and Permissions**
   - **Question:** Are there different user roles (admin, regular user, etc.)?
   - **Assumption:** Single user type with ownership-based permissions.
   - **Impact:** No role-based access control.

---

## Future Improvements

### With More Time

1. **Timezone Support**
   - Store timezone in calendar model
   - Convert times to user's timezone on frontend
   - Handle DST transitions

2. **Enhanced Recurrence Patterns**
   - "Every N weeks" patterns
   - "Nth weekday of month" patterns (e.g., "2nd Tuesday")
   - Exception dates for recurring appointments

3. **Notification System**
   - Email reminders before appointments
   - SMS notifications option
   - Push notifications for mobile clients

4. **Audit Logging**
   - Track all changes to appointments
   - Undo/redo functionality
   - Activity history per calendar

5. **Batch Operations**
   - Create multiple appointments at once
   - Bulk update/delete
   - Import from external calendars (iCal, Google)

6. **Rate Limiting**
   - Per-user rate limits
   - Per-IP rate limits
   - Protection against abuse

7. **API Versioning**
   - Versioned endpoints
   - Backward compatibility guarantees
   - Deprecation policy

---

## Summary

This implementation prioritizes:
- ✅ Working core functionality
- ✅ Clean, maintainable code
- ✅ Documented assumptions
- ✅ Test coverage

Trade-offs made for delivery speed:
- ⚠️ Limited timezone support
- ⚠️ Basic recurrence patterns only
- ⚠️ Single-instance architecture
- ⚠️ No background job processing