# Ganttdown Full Capabilities Demo

## Basic Task Syntax
- [x] 1. Completed task | @alice | 2025-01-20 to 2025-01-22
- [ ] 2. Pending task | @bob | 2025-01-23 to 2025-01-25
- [ ] 3: Colon syntax also works | @carol | 2025-01-26 to 2025-01-28
- [ ] 4. Explicit status (overdue) | @dave | 2024-12-01 to 2024-12-05

## Date Formats
- [ ] 5. ISO Format | 2025-02-01 to 2025-02-03
- [ ] 6. US Format | 2/4/2025 to 2/6/2025
- [ ] 7. EU Format | 07.02.2025 to 09.02.2025
- [ ] 8. Relative dates | start: today | duration: 3d
- [ ] 9. Relative offset | start: +2d | duration: 2d

## Explicit Field Names
- [ ] 10. Explicit fields | start: 2025-02-15 | end: 2025-02-18 | owner: eve
- [ ] 11. Alternative names | from: 2025-02-19 | due: 2025-02-21 | by: frank
- [ ] 12. Duration usage | begin: 2025-02-22 | length: 5 days

## Dependency Types
- [ ] 13. Basic dependency | 2025-02-10 to 2025-02-12 | depends: 1
- [ ] 14. "After" keyword | 2025-02-13 to 2025-02-15 | after: 13
- [ ] 15. "Requires" keyword | 2025-02-16 to 2025-02-18 | requires: 14
- [ ] 16. Multiple dependencies | 2025-02-19 to 2025-02-21 | depends: 13, 14
- [ ] 17. Range dependency | 2025-02-22 to 2025-02-24 | depends: 13-15

## Complex Dependency Chains (Testing Visuals)
- [ ] 20. Chain Start A | 2025-03-01 to 2025-03-03
- [ ] 21. Chain Start B | 2025-03-01 to 2025-03-03
- [ ] 22. Merge Point | 2025-03-05 to 2025-03-07 | depends: 20, 21
- [ ] 23. Diverge A | 2025-03-08 to 2025-03-10 | depends: 22
- [ ] 24. Diverge B | 2025-03-08 to 2025-03-10 | depends: 22
- [ ] 25. Cross dependency | 2025-03-12 to 2025-03-14 | depends: 23
- [ ] 26. Long jump dependency | 2025-03-15 to 2025-03-17 | depends: 20

## Assignee Formats
- [ ] 30. Standard mention | @alice
- [ ] 31. Multiple mentions | @bob @carol | 2025-03-20 to 2025-03-22
- [ ] 32. Comma separated | by: Dave, Eve | 2025-03-23 to 2025-03-25
- [ ] 33. "And" separator | owner: Frank and Grace | 2025-03-26 to 2025-03-28
- [ ] 34. Mixed format | @heidi, Ivan | 2025-03-29 to 2025-03-31
