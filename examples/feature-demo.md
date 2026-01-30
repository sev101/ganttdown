# Feature Demo - MVP Complete

## Flexible Syntax Examples
- [x] 1. Completed task (green) | @alice | 2025-01-20 to 2025-01-24 | depends: none
- [ ] 2. In-progress task (orange) | by: Bob and Lisa | 2025-01-25 to 2025-01-30 | after: 1
- [ ] 3. Pending task (blue) | owner: Carol | 2025-02-01 to 2025-02-05 | requires: 2
- [ ] 4. Overdue task (red) | assignee: Dave | 2025-01-10 to 2025-01-15 | depends: none

## Date Format Examples
- [ ] 5. ISO dates work | @team | 2025-01-28 to 2025-02-02 | depends: none
- [ ] 6. US dates work | @team | 1/28/2025 to 2/5/2025 | depends: 5
- [ ] 7. European dates | @team | 28.01.2025 to 05.02.2025 | depends: none

## Dependency Chain
- [ ] 8. First in chain | @alice | 2025-02-03 to 2025-02-05 | depends: none
- [ ] 9. Second in chain | @bob | 2025-02-06 to 2025-02-08 | depends: 8
- [ ] 10. Third in chain | @carol | 2025-02-09 to 2025-02-12 | depends: 9
- [ ] 11. Depends on multiple | @dave | 2025-02-10 to 2025-02-15 | depends: 8, 9
