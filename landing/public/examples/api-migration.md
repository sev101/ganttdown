# API Migration – REST v1 to v2

## Preparation
- [x] 1. Audit v1 endpoints and document breaking changes | @leon | 2026-01-12 to 2026-01-19 | depends: none
- [x] 2. Design v2 schema and write migration guide | @leon | 2026-01-20 to 2026-01-28 | depends: 1
- [ ] 3. Set up v2 routing and versioned middleware | @anna | 2026-01-26 to 2026-02-02 | depends: 2

## Migration
- [ ] 4. Implement v2 endpoint handlers | @anna | 2026-02-02 to 2026-02-13 | depends: 3
- [ ] 5. Update client SDK and generate docs | @leon | 2026-02-09 to 2026-02-18 | depends: 4
- [ ] 6. Add deprecation headers to v1 responses | @anna | 2026-02-11 to 2026-02-16 | depends: 4

## Rollout
- [ ] 7. Canary deploy and integration smoke tests | @leon, @anna | 2026-02-18 to 2026-02-23 | depends: 5, 6
- [ ] 8. Notify consumers and begin v1 sunset window | @leon | 2026-02-23 to 2026-02-27 | depends: 7
- [ ] 9. Decommission v1 and close migration | @anna | 2026-03-02 to 2026-03-06 | depends: 8
