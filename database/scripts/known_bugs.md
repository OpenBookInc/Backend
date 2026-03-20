### Incorrect fill quantities when matching across all lineups (reported 2026-03-10)

When a pool has 40 total_units and 2 legs (4 lineups), placing 3 resting orders on 3 different lineup indices each with portion 250,000, then sending an aggressor order on the remaining lineup index with portion 20 to complete the match: the fill quantities are wrong. The aggressor receives only 1 matched quantity and a resting order receives 37 matched quantity, rather than the expected distribution.

**To reproduce (via tester → matching server):**
1. DefinePool: total_units=40, num_lineups=4
2. NewOrder on lineup 0: portion=250,000, quantity=N
3. NewOrder on lineup 1: portion=250,000, quantity=N
4. NewOrder on lineup 2: portion=250,000, quantity=N
5. NewOrder on lineup 3 (aggressor): portion=20, quantity=N → triggers match

**Expected:** Fill quantities distributed correctly across all 4 orders.
**Actual:** Aggressor gets matched_quantity=1, one resting order gets matched_quantity=37.

**Resolution:** Add a unit test in `matching_server/src/entry_pool.rs` reproducing this exact scenario and fix the matching logic.

### Missing lineup validation in backend (reported 2026-03-19)

The backend currently accepts invalid lineups that should be rejected. Validation should be added in the gateway or app-server (not the database) since this is business logic. This validation should apply both to the order submission flow and to the slates endpoint, so that slates with invalid data are never created in the database in the first place. Three cases need to be blocked:

1. **Orders for slates with fewer than 2 legs.** A slate must have at least 2 legs to be valid.
2. **Orders containing 2+ markets from the same player and/or player stat type.** For example, a lineup should not include two passing props for the same quarterback. Check PrizePicks for reference on what restrictions they enforce around duplicate player/stat-type combinations.
3. **Orders where all markets are from the same team.** Lineups should require some diversity across teams.

**Resolution:** Add `shouldExclude()`-style validation logic in the gateway or app-server to reject these lineups before they reach the matching engine. The same validation should also be enforced in the slates endpoint to prevent invalid slates from being persisted to the database. Consult AI for the best placement of this business logic within the existing architecture.

### No alerting for critical backend logic errors (reported 2026-03-19)

The backend server logs critical logic errors (e.g., unhandled gRPC message types, unhandled gateway event types) to stdout only. There is no alerting or notification system in place, so these errors go unnoticed until someone manually checks the logs. This was discovered when `OrderPoolSnapshot` messages were silently dropped with a log line `"grpc-gateway: unhandled message type"` that went undetected.

**What's needed:**
1. Structured logging with severity levels (ERROR vs INFO) so critical logic errors are distinguishable from normal operation logs.
2. An alerting/monitoring integration that notifies the team when critical errors occur. Investigate whether Supabase has built-in log monitoring or if an external tool (e.g., Sentry, Datadog, PagerDuty) is needed.
3. A sweep of all `log.Printf` calls in the app-server to categorize which are informational vs. critical errors that should trigger alerts.

**Resolution:** Set up structured logging with severity levels and integrate with a monitoring/alerting service. Ensure that unhandled message types, unknown orders, and similar logic errors trigger immediate notifications.

## Resolved Investigations

### "Postponed" games in game_statuses (investigated 2026-02-28)

Games marked as "postponed" in game_statuses may look like a bug, but they are expected behavior. When a game is postponed, Sportradar keeps the original game_id with a "postponed" status permanently and creates a new, separate game_id for the makeup game. The makeup game gets its own "closed" status once played.

Example: game_id 1062 (Bulls vs Heat, originally scheduled 2026-01-09 UTC 2026-01-08 PT) is permanently "postponed". The makeup game was assigned game_id 57976 (scheduled 2026-01-30 UTC 2026-01-29 PT) and has status "closed".

This means the ./grade_market_outcomes script will skip postponed games since they are never marked "closed", which is correct — any markets for the makeup game would be tied to the new game_id. If markets were placed against the original postponed game_id, those would need to be voided or manually reassigned.
