# SaaS Platform Rebuild – Q1 2026

Full platform rewrite targeting microservices architecture. Go-live: March 2026.

## Discovery & Architecture
- [x] 1. Stakeholder interviews and requirements | @emma @liam | 2026-01-05 to 2026-01-09
- [x] 2. Architecture decision records | @liam | 2026-01-12 to 2026-01-16 | depends: 1
- [x] 3. API contract design and OpenAPI specs | @emma | 2026-01-12 to 2026-01-20 | depends: 1
- [ ] 4. Security threat model and compliance audit | @noah | 2026-01-19 to 2026-01-30 | depends: 2
- [ ] 5. Infrastructure cost estimate | @liam | 2026-01-22 to 2026-01-28 | depends: 2

## Backend Services
- [x] 6. Auth service with OAuth2 and RBAC | @noah | 2026-01-15 to 2026-01-28 | depends: 2
- [ ] 7. User management and profile service | @noah | 2026-01-29 to 2026-02-10 | depends: 6
- [ ] 8. Billing engine and Stripe integration | @liam | 2026-01-26 to 2026-02-13 | depends: 3
- [ ] 9. Notification service with email and push | @emma | 2026-02-02 to 2026-02-12 | depends: 3
- [ ] 10. Event bus and async job processing | @liam | 2026-02-09 to 2026-02-20 | depends: 8
- [ ] 11. API gateway and rate limiting | @noah | 2026-02-16 to 2026-02-25 | depends: 7, 10

## Frontend Application
- [ ] 12. Design system and component library | @olivia | 2026-01-19 to 2026-02-06 | depends: 3
- [ ] 13. Authentication flows and session management | @olivia | 2026-02-02 to 2026-02-13 | depends: 6, 12
- [ ] 14. Dashboard and analytics views | @olivia | 2026-02-09 to 2026-02-20 | depends: 12
- [ ] 15. Billing portal and subscription management | @olivia @liam | 2026-02-16 to 2026-02-27 | depends: 8, 14
- [ ] 16. Notification centre and preferences | @olivia | 2026-02-23 to 2026-03-04 | depends: 9, 14

## Data & Migration
- [ ] 17. Schema migration scripts and validation | @emma | 2026-02-05 to 2026-02-16 | depends: 7, 8
- [ ] 18. Legacy data ETL pipeline | @emma @noah | 2026-02-16 to 2026-02-27 | depends: 17
- [ ] 19. Data integrity verification suite | @emma | 2026-02-25 to 2026-03-06 | depends: 18

## Quality & Release
- [ ] 20. End-to-end test suite | @noah | 2026-02-23 to 2026-03-06 | depends: 11, 15, 16
- [ ] 21. Load testing and performance benchmarks | @liam | 2026-03-02 to 2026-03-10 | depends: 20
- [ ] 22. Staging deployment and UAT sign-off | by: Emma, Noah | 2026-03-09 to 2026-03-16 | depends: 19, 21
- [ ] 23. Production cutover and monitoring | owner: Liam and Emma | 2026-03-16 to 2026-03-20 | depends: 22
