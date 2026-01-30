// Package renderer handles Gantt chart visualization output.
package renderer

import (
	"fmt"
	"html"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/ganttdown/ganttdown/internal/model"
)

// taskPosition stores the calculated position of a task bar.
type taskPosition struct {
	task      *model.Task
	barX      int
	barY      int
	barWidth  int
	barHeight int
	rowIndex  int // Row index for routing calculations
}

// dependency represents a dependency relationship for rendering.
type dependency struct {
	fromID int
	toID   int
	from   *taskPosition
	to     *taskPosition
}

// Route type constants for classification
const (
	routeDirect       = iota // Same row, target to right
	routeSimpleDown          // Target below with horizontal gap
	routeSimpleUp            // Target above with horizontal gap
	routeWrapAround          // Target left or overlapping
	routeLongDistance        // Spans 5+ rows
)

// routeSegment represents a single segment of a dependency line
type routeSegment struct {
	x1, y1    int
	x2, y2    int
	direction string // "horizontal" or "vertical"
}

// routePlan contains the complete routing plan for one dependency
type routePlan struct {
	fromID    int
	toID      int
	from      *taskPosition
	to        *taskPosition
	segments  []routeSegment
	exitY     int    // Y position on source bar's right edge
	entryY    int    // Y position on target bar's left edge
	routeType int    // Classification constant
	priority  int    // Higher priority = allocate first
	color     string // Color for this line (for crossing differentiation)
}

// yRange represents a vertical range occupied by a route segment
type yRange struct {
	minY, maxY int
	routeID    int
}

// channelGrid manages vertical routing channels globally
type channelGrid struct {
	spacing   int              // Pixels between channels (default: 12)
	occupancy map[int][]yRange // X position -> occupied Y ranges
	minX      int              // Leftmost valid X for channels
	maxX      int              // Rightmost valid X for channels
}

// crossing represents where two routes cross
type crossing struct {
	route1Idx int
	route2Idx int
	x, y      int
}

// spacingConfig holds adaptive spacing values
type spacingConfig struct {
	baseHorizontalGap int
	verticalGap       int
	channelSpacing    int
	cornerRadius      int
	minNudgeDistance  int
}

// classifyRoute determines the routing strategy needed for a dependency
func classifyRoute(from, to *taskPosition) int {
	horizontalGap := to.barX - (from.barX + from.barWidth)
	rowDiff := to.rowIndex - from.rowIndex

	// Same row with enough space: direct horizontal
	if rowDiff == 0 && horizontalGap > 30 {
		return routeDirect
	}

	// Long distance: spans 5 or more rows
	if abs(rowDiff) >= 5 {
		return routeLongDistance
	}

	// Target starts after source ends (positive gap): simple L-shape works
	if horizontalGap > 20 {
		if rowDiff > 0 {
			return routeSimpleDown
		}
		return routeSimpleUp
	}

	// Need to wrap around (target overlaps or is to the left)
	return routeWrapAround
}

// calculateRoutePriority assigns priority for channel allocation order
// Higher priority routes get allocated first (they're hardest to reroute)
func calculateRoutePriority(from, to *taskPosition) int {
	priority := 0
	rowSpan := abs(to.rowIndex - from.rowIndex)
	routeType := classifyRoute(from, to)

	// Long-distance routes need unobstructed channels
	priority += rowSpan * 10

	// Wrap-around routes need more channel space
	if routeType == routeWrapAround {
		priority += 50
	}

	// Long-distance routes are highest priority
	if routeType == routeLongDistance {
		priority += 100
	}

	return priority
}

// defaultSpacingConfig returns default spacing values
func defaultSpacingConfig() spacingConfig {
	return spacingConfig{
		baseHorizontalGap: 25, // Generous gap from task bars
		verticalGap:       15, // Space between rows for routing
		channelSpacing:    15, // Space between parallel lines
		cornerRadius:      5,  // Smooth rounded corners
		minNudgeDistance:  12, // Minimum separation for nudged lines
	}
}

// calculateAdaptiveSpacing adjusts spacing based on diagram complexity
func calculateAdaptiveSpacing(numDeps, numTasks int) spacingConfig {
	config := defaultSpacingConfig()

	if numTasks == 0 {
		return config
	}

	// Calculate connection density
	density := float64(numDeps) / float64(numTasks)

	// Increase spacing for dense diagrams
	if density > 1.5 {
		config.baseHorizontalGap = 20
		config.channelSpacing = 14
		config.verticalGap = 12
	}

	if density > 2.5 {
		config.baseHorizontalGap = 25
		config.channelSpacing = 18
		config.verticalGap = 16
	}

	return config
}

// allocateConnectionPoints distributes exit/entry Y positions on task bars
// Routes going down exit lower, routes going up exit higher (prevents crossings)
func allocateConnectionPoints(routes []*routePlan) {
	// Group routes by source task (for exit points)
	exitGroups := make(map[int][]*routePlan)
	// Group routes by target task (for entry points)
	entryGroups := make(map[int][]*routePlan)

	for _, route := range routes {
		exitGroups[route.fromID] = append(exitGroups[route.fromID], route)
		entryGroups[route.toID] = append(entryGroups[route.toID], route)
	}

	// Allocate exit points for each source task
	for _, group := range exitGroups {
		allocateExitPoints(group)
	}

	// Allocate entry points for each target task
	for _, group := range entryGroups {
		allocateEntryPoints(group)
	}
}

// allocateExitPoints distributes exit Y positions on the right edge of a source bar
func allocateExitPoints(routes []*routePlan) {
	if len(routes) == 0 {
		return
	}

	// Sort by target row index: routes going down first (lower exit), then up (higher exit)
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].to.rowIndex > routes[j].to.rowIndex
	})

	from := routes[0].from
	// Use 70% of bar height for connections (leaving margins)
	usableHeight := int(float64(from.barHeight) * 0.7)
	startY := from.barY + (from.barHeight-usableHeight)/2

	if len(routes) == 1 {
		routes[0].exitY = from.barY + from.barHeight/2
		return
	}

	// Distribute evenly
	step := usableHeight / (len(routes) - 1)
	for i, route := range routes {
		route.exitY = startY + i*step
	}
}

// allocateEntryPoints distributes entry Y positions on the left edge of a target bar
func allocateEntryPoints(routes []*routePlan) {
	if len(routes) == 0 {
		return
	}

	// Sort by source row index: routes from above first (higher entry), then from below (lower entry)
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].from.rowIndex < routes[j].from.rowIndex
	})

	to := routes[0].to
	// Use 70% of bar height for connections
	usableHeight := int(float64(to.barHeight) * 0.7)
	startY := to.barY + (to.barHeight-usableHeight)/2

	if len(routes) == 1 {
		routes[0].entryY = to.barY + to.barHeight/2
		return
	}

	// Distribute evenly
	step := usableHeight / (len(routes) - 1)
	for i, route := range routes {
		route.entryY = startY + i*step
	}
}

// newChannelGrid creates a new channel grid for routing
func newChannelGrid(minX, maxX, spacing int) *channelGrid {
	return &channelGrid{
		spacing:   spacing,
		occupancy: make(map[int][]yRange),
		minX:      minX,
		maxX:      maxX,
	}
}

// findBestChannel finds the best X position for a vertical segment
func (g *channelGrid) findBestChannel(minY, maxY, preferredX int, allTasks map[int]*taskPosition, config spacingConfig) int {
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	// Generate candidate positions
	candidates := g.generateCandidates(preferredX, 25, config.channelSpacing)

	bestScore := -999999
	bestX := preferredX

	for _, x := range candidates {
		// Skip if blocked by task bar
		if g.isBlockedByTask(x, minY, maxY, allTasks) {
			continue
		}

		score := g.scoreChannel(x, minY, maxY, preferredX, config)
		if score > bestScore {
			bestScore = score
			bestX = x
		}
	}

	return bestX
}

// generateCandidates creates a list of candidate X positions around preferred
func (g *channelGrid) generateCandidates(preferredX, count, spacing int) []int {
	candidates := make([]int, 0, count*2+1)

	// Start with preferred position
	candidates = append(candidates, preferredX)

	// Add positions on both sides
	for i := 1; i <= count; i++ {
		rightX := preferredX + i*spacing
		leftX := preferredX - i*spacing

		if rightX <= g.maxX {
			candidates = append(candidates, rightX)
		}
		if leftX >= g.minX {
			candidates = append(candidates, leftX)
		}
	}

	return candidates
}

// scoreChannel assigns a score to a channel position (higher is better)
func (g *channelGrid) scoreChannel(x, minY, maxY, preferredX int, config spacingConfig) int {
	score := 1000

	// Penalize distance from preferred position
	score -= abs(x-preferredX) * 2

	// Penalize proximity to other lines in this channel
	if ranges, exists := g.occupancy[x]; exists {
		for _, r := range ranges {
			gap := g.verticalGap(minY, maxY, r.minY, r.maxY)
			if gap < 30 {
				score -= (30 - gap) * 5
			}
		}
	}

	// Check nearby channels for crowding
	for dx := -config.channelSpacing; dx <= config.channelSpacing; dx += config.channelSpacing {
		if dx == 0 {
			continue
		}
		checkX := x + dx
		if ranges, exists := g.occupancy[checkX]; exists {
			for _, r := range ranges {
				// Penalize if there's a parallel segment nearby
				if g.rangesOverlap(minY, maxY, r.minY, r.maxY) {
					score -= 15
				}
			}
		}
	}

	return score
}

// verticalGap calculates the gap between two Y ranges
func (g *channelGrid) verticalGap(min1, max1, min2, max2 int) int {
	if max1 < min2 {
		return min2 - max1
	}
	if max2 < min1 {
		return min1 - max2
	}
	return 0 // Overlapping
}

// rangesOverlap checks if two Y ranges overlap
func (g *channelGrid) rangesOverlap(min1, max1, min2, max2 int) bool {
	return !(max1 < min2 || max2 < min1)
}

// isBlockedByTask checks if a vertical line at X from minY to maxY would pass through a task bar
func (g *channelGrid) isBlockedByTask(x, minY, maxY int, allTasks map[int]*taskPosition) bool {
	padding := 15 // Generous clearance around task bars for professional appearance

	for _, task := range allTasks {
		// Check horizontal overlap (line X is within task horizontal range plus padding)
		if x >= task.barX-padding && x <= task.barX+task.barWidth+padding {
			// Check vertical overlap
			taskMinY := task.barY - 5  // Small vertical padding too
			taskMaxY := task.barY + task.barHeight + 5
			if g.rangesOverlap(minY, maxY, taskMinY, taskMaxY) {
				return true
			}
		}
	}

	return false
}

// markUsed records that a vertical segment is using a channel
func (g *channelGrid) markUsed(x, minY, maxY, routeID int) {
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	g.occupancy[x] = append(g.occupancy[x], yRange{minY: minY, maxY: maxY, routeID: routeID})
}

// createRoutePlans creates route plans for all dependencies with global optimization
func createRoutePlans(deps []dependency, positions map[int]*taskPosition, config spacingConfig) []*routePlan {
	routes := make([]*routePlan, 0, len(deps))

	// Create initial route plans
	for i, dep := range deps {
		if dep.from == nil || dep.to == nil {
			continue
		}

		route := &routePlan{
			fromID:    dep.fromID,
			toID:      dep.toID,
			from:      dep.from,
			to:        dep.to,
			routeType: classifyRoute(dep.from, dep.to),
			priority:  calculateRoutePriority(dep.from, dep.to),
			color:     "", // Will be assigned later if needed
		}
		route.priority += i // Add index for stable sorting
		routes = append(routes, route)
	}

	// Allocate connection points (prevents immediate crossings)
	allocateConnectionPoints(routes)

	// Sort by priority (highest first)
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].priority > routes[j].priority
	})

	// Create channel grid with bounds based on task positions
	minX := 999999
	maxX := 0
	for _, pos := range positions {
		if pos.barX < minX {
			minX = pos.barX
		}
		if pos.barX+pos.barWidth > maxX {
			maxX = pos.barX + pos.barWidth + 200
		}
	}
	// Ensure minX provides some space to the left of tasks for routing
	minX = minX - config.baseHorizontalGap*4
	if minX < 0 {
		minX = 0
	}
	grid := newChannelGrid(minX, maxX, config.channelSpacing)

	// Plan routes in priority order
	for i, route := range routes {
		planRoute(route, grid, positions, config, i)
	}

	return routes
}

// planRoute selects and executes the appropriate routing strategy
func planRoute(route *routePlan, grid *channelGrid, allTasks map[int]*taskPosition, config spacingConfig, routeIdx int) {
	const arrowInset = 5 // Space before target bar for arrowhead

	startX := route.from.barX + route.from.barWidth
	endX := route.to.barX - arrowInset

	switch route.routeType {
	case routeDirect:
		planDirectRoute(route, startX, endX)
	case routeSimpleDown, routeSimpleUp:
		planSimpleLRoute(route, grid, allTasks, config, startX, endX, routeIdx)
	case routeWrapAround:
		planWrapAroundRoute(route, grid, allTasks, config, startX, endX, routeIdx)
	case routeLongDistance:
		planLongDistanceRoute(route, grid, allTasks, config, startX, endX, routeIdx)
	default:
		planSimpleLRoute(route, grid, allTasks, config, startX, endX, routeIdx)
	}
}

// planDirectRoute creates a simple horizontal line
func planDirectRoute(route *routePlan, startX, endX int) {
	// For direct routes, use midpoint Y
	midY := (route.exitY + route.entryY) / 2
	route.segments = []routeSegment{
		{x1: startX, y1: midY, x2: endX, y2: midY, direction: "horizontal"},
	}
}

// planSimpleLRoute creates an L-shaped path with one vertical segment
func planSimpleLRoute(route *routePlan, grid *channelGrid, allTasks map[int]*taskPosition, config spacingConfig, startX, endX int, routeIdx int) {
	// Position the vertical segment closer to the source for cleaner appearance
	// This creates a "drop down then go right" pattern
	preferredX := startX + config.baseHorizontalGap

	var minY, maxY int
	if route.exitY < route.entryY {
		minY, maxY = route.exitY, route.entryY
	} else {
		minY, maxY = route.entryY, route.exitY
	}

	channelX := grid.findBestChannel(minY, maxY, preferredX, allTasks, config)

	route.segments = []routeSegment{
		{x1: startX, y1: route.exitY, x2: channelX, y2: route.exitY, direction: "horizontal"},
		{x1: channelX, y1: route.exitY, x2: channelX, y2: route.entryY, direction: "vertical"},
		{x1: channelX, y1: route.entryY, x2: endX, y2: route.entryY, direction: "horizontal"},
	}

	grid.markUsed(channelX, minY, maxY, routeIdx)
}

// planWrapAroundRoute creates a clean path when target overlaps horizontally with source
func planWrapAroundRoute(route *routePlan, grid *channelGrid, allTasks map[int]*taskPosition, config spacingConfig, startX, endX int, routeIdx int) {
	// Use generous spacing for professional appearance
	const minGap = 25 // Minimum gap from task bars

	goingDown := route.to.rowIndex > route.from.rowIndex

	// For wrap-around, we route: right from source → down to below row → left to target
	// This creates a clean 3-segment path

	// Find vertical channel position - should be to the RIGHT of both source end and target start
	// This ensures the line doesn't backtrack unnecessarily
	channelX := startX + minGap

	// Make sure the channel is clear
	var minY, maxY int
	if goingDown {
		minY = route.exitY
		maxY = route.entryY
	} else {
		minY = route.entryY
		maxY = route.exitY
	}
	channelX = grid.findBestChannel(minY, maxY, channelX, allTasks, config)

	// Simple 3-segment path: horizontal right, vertical down/up, horizontal to target
	route.segments = []routeSegment{
		{x1: startX, y1: route.exitY, x2: channelX, y2: route.exitY, direction: "horizontal"},
		{x1: channelX, y1: route.exitY, x2: channelX, y2: route.entryY, direction: "vertical"},
		{x1: channelX, y1: route.entryY, x2: endX, y2: route.entryY, direction: "horizontal"},
	}

	grid.markUsed(channelX, minY, maxY, routeIdx)
}

// planLongDistanceRoute creates a path for dependencies spanning many rows
// Uses an extended simple L-shape when possible, otherwise falls back to wrap-around
func planLongDistanceRoute(route *routePlan, grid *channelGrid, allTasks map[int]*taskPosition, config spacingConfig, startX, endX int, routeIdx int) {
	horizontalGap := endX - startX

	// If there's enough horizontal space, use a simple L-shape with a channel on the right side
	if horizontalGap > config.baseHorizontalGap*3 {
		// Find a channel between source and target
		preferredX := startX + config.baseHorizontalGap*2
		channelX := grid.findBestChannel(route.exitY, route.entryY, preferredX, allTasks, config)

		route.segments = []routeSegment{
			{x1: startX, y1: route.exitY, x2: channelX, y2: route.exitY, direction: "horizontal"},
			{x1: channelX, y1: route.exitY, x2: channelX, y2: route.entryY, direction: "vertical"},
			{x1: channelX, y1: route.entryY, x2: endX, y2: route.entryY, direction: "horizontal"},
		}

		grid.markUsed(channelX, route.exitY, route.entryY, routeIdx)
		return
	}

	// Otherwise, use wrap-around routing
	planWrapAroundRoute(route, grid, allTasks, config, startX, endX, routeIdx)
}

// detectCrossings finds all points where routes cross each other
func detectCrossings(routes []*routePlan) []crossing {
	var crossings []crossing

	for i := 0; i < len(routes); i++ {
		for j := i + 1; j < len(routes); j++ {
			for _, seg1 := range routes[i].segments {
				for _, seg2 := range routes[j].segments {
					if x, y, crosses := segmentsCross(seg1, seg2); crosses {
						crossings = append(crossings, crossing{
							route1Idx: i,
							route2Idx: j,
							x:         x,
							y:         y,
						})
					}
				}
			}
		}
	}

	return crossings
}

// segmentsCross checks if two segments cross and returns the crossing point
func segmentsCross(s1, s2 routeSegment) (int, int, bool) {
	// Only check horizontal vs vertical crossings
	if s1.direction == s2.direction {
		return 0, 0, false
	}

	var horiz, vert routeSegment
	if s1.direction == "horizontal" {
		horiz, vert = s1, s2
	} else {
		horiz, vert = s2, s1
	}

	// Horizontal segment Y must be within vertical segment's Y range
	minY, maxY := vert.y1, vert.y2
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	if horiz.y1 < minY || horiz.y1 > maxY {
		return 0, 0, false
	}

	// Vertical segment X must be within horizontal segment's X range
	minX, maxX := horiz.x1, horiz.x2
	if minX > maxX {
		minX, maxX = maxX, minX
	}

	if vert.x1 < minX || vert.x1 > maxX {
		return 0, 0, false
	}

	return vert.x1, horiz.y1, true
}

// Colors for differentiating crossing lines
var crossingColors = []string{
	"#9E9E9E", // Default gray
	"#6B7280", // Darker gray
	"#78909C", // Blue-gray
	"#8D6E63", // Brown-gray
}

// assignCrossingColors gives different colors to routes that cross each other
func assignCrossingColors(routes []*routePlan, crossings []crossing) {
	// Build a graph of which routes cross
	crossesMap := make(map[int]map[int]bool)
	for _, c := range crossings {
		if crossesMap[c.route1Idx] == nil {
			crossesMap[c.route1Idx] = make(map[int]bool)
		}
		if crossesMap[c.route2Idx] == nil {
			crossesMap[c.route2Idx] = make(map[int]bool)
		}
		crossesMap[c.route1Idx][c.route2Idx] = true
		crossesMap[c.route2Idx][c.route1Idx] = true
	}

	// Assign colors using greedy graph coloring
	routeColors := make(map[int]int)
	for i := range routes {
		// Find colors used by crossing neighbors
		usedColors := make(map[int]bool)
		for neighbor := range crossesMap[i] {
			if color, exists := routeColors[neighbor]; exists {
				usedColors[color] = true
			}
		}

		// Assign first available color
		for colorIdx := 0; colorIdx < len(crossingColors); colorIdx++ {
			if !usedColors[colorIdx] {
				routeColors[i] = colorIdx
				break
			}
		}
	}

	// Apply colors to routes
	for i, route := range routes {
		colorIdx := routeColors[i]
		route.color = crossingColors[colorIdx]
	}
}

// nudgeOverlappingSegments separates segments that are too close together
func nudgeOverlappingSegments(routes []*routePlan, config spacingConfig) {
	// Collect all vertical segments with their route index
	type indexedSegment struct {
		routeIdx int
		segIdx   int
		seg      *routeSegment
	}

	var verticals []indexedSegment
	for ri, route := range routes {
		for si := range route.segments {
			if route.segments[si].direction == "vertical" {
				verticals = append(verticals, indexedSegment{
					routeIdx: ri,
					segIdx:   si,
					seg:      &route.segments[si],
				})
			}
		}
	}

	// Group by approximate X position
	groups := make(map[int][]indexedSegment)
	tolerance := config.channelSpacing

	for _, v := range verticals {
		// Round to nearest tolerance boundary
		groupKey := (v.seg.x1 / tolerance) * tolerance
		groups[groupKey] = append(groups[groupKey], v)
	}

	// Check each group for overlaps
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}

		// Sort by midpoint Y for consistent ordering
		sort.Slice(group, func(i, j int) bool {
			mid1 := (group[i].seg.y1 + group[i].seg.y2) / 2
			mid2 := (group[j].seg.y1 + group[j].seg.y2) / 2
			return mid1 < mid2
		})

		// Check for Y-range overlaps and nudge
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				seg1 := group[i].seg
				seg2 := group[j].seg

				min1, max1 := seg1.y1, seg1.y2
				if min1 > max1 {
					min1, max1 = max1, min1
				}
				min2, max2 := seg2.y1, seg2.y2
				if min2 > max2 {
					min2, max2 = max2, min2
				}

				// Check if they overlap vertically and are close horizontally
				if !(max1 < min2 || max2 < min1) && abs(seg1.x1-seg2.x1) < config.minNudgeDistance {
					// Nudge apart
					nudge := config.minNudgeDistance / 2
					seg1.x1 -= nudge
					seg1.x2 -= nudge
					seg2.x1 += nudge
					seg2.x2 += nudge

					// Update connected horizontal segments
					updateConnectedHorizontals(routes[group[i].routeIdx], group[i].segIdx, -nudge)
					updateConnectedHorizontals(routes[group[j].routeIdx], group[j].segIdx, nudge)
				}
			}
		}
	}
}

// updateConnectedHorizontals adjusts horizontal segments connected to a nudged vertical
func updateConnectedHorizontals(route *routePlan, vertIdx int, dx int) {
	// Update horizontal segment before the vertical
	if vertIdx > 0 {
		prev := &route.segments[vertIdx-1]
		if prev.direction == "horizontal" {
			prev.x2 += dx
		}
	}

	// Update horizontal segment after the vertical
	if vertIdx < len(route.segments)-1 {
		next := &route.segments[vertIdx+1]
		if next.direction == "horizontal" {
			next.x1 += dx
		}
	}
}

// getCrossingsOnSegment returns crossings that occur on a specific segment
func getCrossingsOnSegment(routeIdx int, seg routeSegment, crossings []crossing) []crossing {
	var result []crossing
	for _, c := range crossings {
		if c.route1Idx != routeIdx && c.route2Idx != routeIdx {
			continue
		}

		// Check if crossing point is on this segment
		if seg.direction == "horizontal" {
			minX, maxX := seg.x1, seg.x2
			if minX > maxX {
				minX, maxX = maxX, minX
			}
			if c.x >= minX && c.x <= maxX && c.y == seg.y1 {
				result = append(result, c)
			}
		} else {
			minY, maxY := seg.y1, seg.y2
			if minY > maxY {
				minY, maxY = maxY, minY
			}
			if c.y >= minY && c.y <= maxY && c.x == seg.x1 {
				result = append(result, c)
			}
		}
	}

	// Sort by position along segment
	sort.Slice(result, func(i, j int) bool {
		if seg.direction == "horizontal" {
			return result[i].x < result[j].x
		}
		return result[i].y < result[j].y
	})

	return result
}

// SVGRenderer generates SVG output for Gantt charts.
type SVGRenderer struct {
	// Layout configuration
	LeftMargin     int // Width of task label area
	TopMargin      int // Height of timeline header
	RowHeight      int // Height of each task row
	RowPadding     int // Padding within each row
	PixelsPerDay   int // Width of one day in the timeline
	SectionPadding int // Extra space before section headers

	// Colors
	PendingColor    string
	InProgressColor string
	CompletedColor  string
	OverdueColor    string
	GridColor       string
	TextColor       string
	SectionColor    string
	HeaderBgColor   string
	TodayColor      string
	ArrowColor      string

	// Options
	ShowDependencies bool      // Whether to draw dependency arrows
	ShowTodayMarker  bool      // Whether to draw today marker
	Now              time.Time // Current time for status calculations
}

// NewSVGRenderer creates a renderer with default settings.
func NewSVGRenderer() *SVGRenderer {
	return &SVGRenderer{
		LeftMargin:     300,
		TopMargin:      60,
		RowHeight:      40,
		RowPadding:     8,
		PixelsPerDay:   30,
		SectionPadding: 20,

		PendingColor:    "#4A90D9", // Blue
		InProgressColor: "#F5A623", // Orange
		CompletedColor:  "#7CB342", // Green
		OverdueColor:    "#D0021B", // Red
		GridColor:       "#E0E0E0",
		TextColor:       "#333333",
		SectionColor:    "#666666",
		HeaderBgColor:   "#F5F5F5",
		TodayColor:      "#FF6B6B", // Coral red
		ArrowColor:      "#9E9E9E", // Neutral gray

		ShowDependencies: true,
		ShowTodayMarker:  true,
		Now:              time.Now(),
	}
}

// Render generates SVG output for the given project.
func (r *SVGRenderer) Render(w io.Writer, project *model.Project) error {
	// Calculate date range
	startDate, endDate := project.DateRange()
	if startDate.IsZero() {
		return fmt.Errorf("no tasks with dates found")
	}

	// Extend dates to include some padding
	startDate = startDate.AddDate(0, 0, -1)
	endDate = endDate.AddDate(0, 0, 2)

	// Calculate dimensions
	totalDays := int(endDate.Sub(startDate).Hours()/24) + 1
	chartWidth := totalDays * r.PixelsPerDay

	// Calculate total height (accounting for sections)
	totalRows := 0
	for _, section := range project.Sections {
		totalRows++ // Section header row
		totalRows += len(section.Tasks)
	}
	chartHeight := totalRows*r.RowHeight + r.TopMargin

	// Total SVG dimensions
	svgWidth := r.LeftMargin + chartWidth + 20
	svgHeight := chartHeight + 20

	// Build task position map for dependency arrows
	taskPositions := make(map[int]*taskPosition)
	var dependencies []dependency
	currentY := r.TopMargin
	rowIndex := 0

	for _, section := range project.Sections {
		currentY += r.RowHeight // Section header
		rowIndex++

		for i := range section.Tasks {
			task := &section.Tasks[i]
			pos := r.calculateTaskPosition(task, currentY, startDate, rowIndex)
			taskPositions[task.ID] = pos

			// Collect dependencies
			for _, depID := range task.Dependencies {
				dependencies = append(dependencies, dependency{
					fromID: depID,
					toID:   task.ID,
				})
			}

			currentY += r.RowHeight
			rowIndex++
		}
	}

	// Resolve dependency positions
	for i := range dependencies {
		dependencies[i].from = taskPositions[dependencies[i].fromID]
		dependencies[i].to = taskPositions[dependencies[i].toID]
	}

	// Start SVG
	fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
`, svgWidth, svgHeight, svgWidth, svgHeight)

	// Add styles and markers
	r.writeStyles(w)
	r.writeMarkers(w)

	// Background
	fmt.Fprintf(w, `  <rect width="100%%" height="100%%" fill="white"/>
`)

	// Title
	fmt.Fprintf(w, `  <text x="%d" y="25" class="title">%s</text>
`, r.LeftMargin/2, html.EscapeString(project.Title))

	// Timeline header background
	fmt.Fprintf(w, `  <rect x="%d" y="35" width="%d" height="25" fill="%s"/>
`, r.LeftMargin, chartWidth, r.HeaderBgColor)

	// Draw timeline
	r.drawTimeline(w, startDate, endDate)

	// Draw grid lines
	r.drawGridLines(w, startDate, endDate, chartHeight)

	// Draw today marker (behind everything)
	if r.ShowTodayMarker {
		r.drawTodayMarker(w, startDate, endDate, chartHeight)
	}

	// Draw dependency arrows FIRST (behind task bars)
	if r.ShowDependencies && len(dependencies) > 0 {
		fmt.Fprintf(w, `  <g class="dependencies">
`)
		r.drawDependencyArrows(w, dependencies, taskPositions)
		fmt.Fprintf(w, `  </g>
`)
	}

	// Draw sections and tasks (on top of arrows)
	currentY = r.TopMargin
	for _, section := range project.Sections {
		// Section header
		fmt.Fprintf(w, `  <text x="10" y="%d" class="section">%s</text>
`, currentY+r.RowHeight/2+5, html.EscapeString(section.Name))

		// Section separator line
		fmt.Fprintf(w, `  <line x1="0" y1="%d" x2="%d" y2="%d" class="section-line"/>
`, currentY+r.RowHeight, svgWidth, currentY+r.RowHeight)

		currentY += r.RowHeight

		// Tasks
		for i := range section.Tasks {
			task := &section.Tasks[i]
			r.drawTask(w, task, currentY, startDate)
			currentY += r.RowHeight
		}
	}

	// Close SVG
	fmt.Fprintf(w, `</svg>
`)

	return nil
}

// calculateTaskPosition calculates the position of a task bar.
func (r *SVGRenderer) calculateTaskPosition(task *model.Task, y int, startDate time.Time, rowIndex int) *taskPosition {
	dayOffset := int(task.StartDate.Sub(startDate).Hours() / 24)
	barX := r.LeftMargin + dayOffset*r.PixelsPerDay
	barWidth := task.Duration() * r.PixelsPerDay
	barY := y + r.RowPadding
	barHeight := r.RowHeight - 2*r.RowPadding

	if barWidth < 20 {
		barWidth = 20
	}

	return &taskPosition{
		task:      task,
		barX:      barX,
		barY:      barY,
		barWidth:  barWidth,
		barHeight: barHeight,
		rowIndex:  rowIndex,
	}
}

// writeStyles outputs the CSS styles for the SVG.
func (r *SVGRenderer) writeStyles(w io.Writer) {
	fmt.Fprintf(w, `  <defs>
    <style type="text/css">
      .title { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 18px; font-weight: 600; fill: %s; }
      .section { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 14px; font-weight: 600; fill: %s; }
      .task-label { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 12px; fill: %s; }
      .task-id { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 11px; fill: %s; font-weight: 600; }
      .assignee { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 10px; fill: #888888; }
      .timeline-label { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 10px; fill: %s; text-anchor: middle; }
      .grid-line { stroke: %s; stroke-width: 1; }
      .section-line { stroke: %s; stroke-width: 2; }
      .task-bar { rx: 4; ry: 4; }
      .task-bar-pending { fill: %s; }
      .task-bar-in-progress { fill: %s; }
      .task-bar-completed { fill: %s; }
      .task-bar-overdue { fill: %s; }
      .bar-text { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 10px; fill: white; text-anchor: middle; font-weight: 500; }
      .today-line { stroke: %s; stroke-width: 2; stroke-dasharray: 6,4; }
      .today-label { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 9px; fill: %s; text-anchor: middle; font-weight: 500; }
      .dependency-line { stroke: %s; stroke-width: 1.5; fill: none; }
    </style>
  </defs>
`, r.TextColor, r.SectionColor, r.TextColor, r.PendingColor,
		r.TextColor, r.GridColor, r.GridColor,
		r.PendingColor, r.InProgressColor, r.CompletedColor, r.OverdueColor,
		r.TodayColor, r.TodayColor, r.ArrowColor)
}

// writeMarkers outputs SVG marker definitions for arrows.
func (r *SVGRenderer) writeMarkers(w io.Writer) {
	fmt.Fprintf(w, `  <defs>
`)
	// Default arrowhead
	fmt.Fprintf(w, `    <marker id="arrow" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto" markerUnits="strokeWidth">
      <path d="M0,0 L8,3 L0,6 L2,3 Z" fill="%s"/>
    </marker>
`, r.ArrowColor)

	// Color-specific arrowheads for crossing differentiation
	for _, color := range crossingColors {
		colorID := strings.TrimPrefix(color, "#")
		fmt.Fprintf(w, `    <marker id="arrow-%s" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto" markerUnits="strokeWidth">
      <path d="M0,0 L8,3 L0,6 L2,3 Z" fill="%s"/>
    </marker>
`, colorID, color)
	}

	fmt.Fprintf(w, `  </defs>
`)
}

// drawTimeline draws the date labels at the top.
// drawTimeline draws the date labels at the top.
func (r *SVGRenderer) drawTimeline(w io.Writer, startDate, endDate time.Time) {
	current := startDate
	for !current.After(endDate) {
		dayOffset := int(current.Sub(startDate).Hours() / 24)
		x := r.LeftMargin + dayOffset*r.PixelsPerDay

		// Draw day marker for Mondays or first day of month
		if current.Weekday() == time.Monday || current.Day() == 1 {
			label := current.Format("Jan 2")
			fmt.Fprintf(w, `  <text x="%d" y="52" class="timeline-label">%s</text>
`, x, label)
		}

		current = current.AddDate(0, 0, 1)
	}
}

// drawGridLines draws vertical grid lines for weeks.
func (r *SVGRenderer) drawGridLines(w io.Writer, startDate, endDate time.Time, chartHeight int) {
	current := startDate
	for !current.After(endDate) {
		dayOffset := int(current.Sub(startDate).Hours() / 24)
		x := r.LeftMargin + dayOffset*r.PixelsPerDay

		// Draw line for Mondays
		if current.Weekday() == time.Monday {
			fmt.Fprintf(w, `  <line x1="%d" y1="%d" x2="%d" y2="%d" class="grid-line"/>
`, x, r.TopMargin, x, chartHeight)
		}

		current = current.AddDate(0, 0, 1)
	}
}

// drawTodayMarker draws a vertical line for today's date.
func (r *SVGRenderer) drawTodayMarker(w io.Writer, startDate, endDate time.Time, chartHeight int) {
	today := time.Date(r.Now.Year(), r.Now.Month(), r.Now.Day(), 0, 0, 0, 0, r.Now.Location())

	// Only draw if today is within the chart range
	if today.Before(startDate) || today.After(endDate) {
		return
	}

	dayOffset := int(today.Sub(startDate).Hours() / 24)
	x := r.LeftMargin + dayOffset*r.PixelsPerDay

	// Draw the vertical line
	fmt.Fprintf(w, `  <line x1="%d" y1="%d" x2="%d" y2="%d" class="today-line"/>
`, x, r.TopMargin-5, x, chartHeight)

	// Draw "Today" label
	fmt.Fprintf(w, `  <text x="%d" y="%d" class="today-label">Today</text>
`, x, r.TopMargin-10)
}

// drawTask draws a single task row.
func (r *SVGRenderer) drawTask(w io.Writer, task *model.Task, y int, startDate time.Time) {
	// Task ID
	fmt.Fprintf(w, `  <text x="15" y="%d" class="task-id">%d.</text>
`, y+r.RowHeight/2+4, task.ID)

	// Task description (truncate if too long)
	desc := task.Description
	if len(desc) > 30 {
		desc = desc[:27] + "..."
	}
	fmt.Fprintf(w, `  <text x="45" y="%d" class="task-label">%s</text>
`, y+r.RowHeight/2+4, html.EscapeString(desc))

	// Assignees
	if len(task.Assignees) > 0 {
		assigneeStr := "@" + strings.Join(task.Assignees, ", @")
		if len(assigneeStr) > 25 {
			assigneeStr = assigneeStr[:22] + "..."
		}
		fmt.Fprintf(w, `  <text x="45" y="%d" class="assignee">%s</text>
`, y+r.RowHeight/2+16, html.EscapeString(assigneeStr))
	}

	// Calculate bar position
	dayOffset := int(task.StartDate.Sub(startDate).Hours() / 24)
	barX := r.LeftMargin + dayOffset*r.PixelsPerDay
	barWidth := task.Duration() * r.PixelsPerDay
	barY := y + r.RowPadding
	barHeight := r.RowHeight - 2*r.RowPadding

	// Ensure minimum bar width
	if barWidth < 20 {
		barWidth = 20
	}

	// Determine bar class based on status
	status := task.Status(r.Now)
	var barClass string
	switch status {
	case model.StatusCompleted:
		barClass = "task-bar task-bar-completed"
	case model.StatusInProgress:
		barClass = "task-bar task-bar-in-progress"
	case model.StatusOverdue:
		barClass = "task-bar task-bar-overdue"
	default:
		barClass = "task-bar task-bar-pending"
	}

	fmt.Fprintf(w, `  <rect x="%d" y="%d" width="%d" height="%d" class="%s"/>
`, barX, barY, barWidth, barHeight, barClass)

	// Duration label on bar (if bar is wide enough)
	if barWidth > 40 {
		durationStr := fmt.Sprintf("%dd", task.Duration())
		fmt.Fprintf(w, `  <text x="%d" y="%d" class="bar-text">%s</text>
`, barX+barWidth/2, barY+barHeight/2+4, durationStr)
	}

	// Row separator
	fmt.Fprintf(w, `  <line x1="0" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="0.5"/>
`, y+r.RowHeight, r.LeftMargin+1000, y+r.RowHeight, r.GridColor)
}

// drawDependencyArrows draws clean elbow connectors between dependent tasks.
// Standard Gantt chart "Finish-to-Start" connectors: from end of source to start of target.
func (r *SVGRenderer) drawDependencyArrows(w io.Writer, deps []dependency, allTasks map[int]*taskPosition) {
	if len(deps) == 0 {
		return
	}

	const (
		cornerRadius = 5  // Rounded corner radius
		minGap       = 15 // Minimum horizontal gap for vertical line placement
	)

	// Sort dependencies for consistent rendering
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].fromID != deps[j].fromID {
			return deps[i].fromID < deps[j].fromID
		}
		return deps[i].toID < deps[j].toID
	})

	// Track used vertical channels to avoid overlapping lines
	usedChannels := make(map[int]bool)

	// Count connections for Y offset calculation
	outCount := make(map[int]int)
	outIndex := make(map[int]int)
	inCount := make(map[int]int)
	inIndex := make(map[int]int)

	for _, dep := range deps {
		outCount[dep.fromID]++
		inCount[dep.toID]++
	}

	for _, dep := range deps {
		if dep.from == nil || dep.to == nil {
			continue
		}

		outIdx := outIndex[dep.fromID]
		outTotal := outCount[dep.fromID]
		outIndex[dep.fromID]++

		inIdx := inIndex[dep.toID]
		inTotal := inCount[dep.toID]
		inIndex[dep.toID]++

		// Start: right edge of source bar, centered vertically (with offset for multiple)
		startX := dep.from.barX + dep.from.barWidth
		startY := dep.from.barY + dep.from.barHeight/2
		if outTotal > 1 {
			spread := dep.from.barHeight * 2 / 3
			startY = dep.from.barY + dep.from.barHeight/6 + (spread * outIdx / (outTotal - 1))
		}

		// End: left edge of target bar, centered vertically (with offset for multiple)
		endX := dep.to.barX
		endY := dep.to.barY + dep.to.barHeight/2
		if inTotal > 1 {
			spread := dep.to.barHeight * 2 / 3
			endY = dep.to.barY + dep.to.barHeight/6 + (spread * inIdx / (inTotal - 1))
		}

		// Determine the vertical channel X position
		var channelX int

		// Key insight: The vertical line must be placed where it won't cross over task bars
		// If target starts AFTER source ends: place channel between them
		// If target starts BEFORE source ends (overlap): place channel AFTER both task bars

		sourceEndX := dep.from.barX + dep.from.barWidth
		targetEndX := dep.to.barX + dep.to.barWidth

		if endX > startX+minGap {
			// Target is clearly to the right - simple case
			// Place vertical channel shortly after source ends
			channelX = startX + minGap
		} else {
			// Target overlaps or is to the left of source end
			// Place vertical channel AFTER the rightmost point of both tasks
			rightMost := max(sourceEndX, targetEndX)
			channelX = rightMost + minGap
		}

		// Avoid overlapping with other vertical channels
		for usedChannels[channelX] {
			channelX += 12
		}
		usedChannels[channelX] = true

		// Build the path
		path := r.buildConnectorPath(startX, startY, endX, endY, channelX, cornerRadius)

		fmt.Fprintf(w, `    <path d="%s" stroke="%s" stroke-width="1.5" fill="none" marker-end="url(#arrow)"/>
`, path, r.ArrowColor)
	}
}

// buildConnectorPath creates an elbow connector path with proper routing
func (r *SVGRenderer) buildConnectorPath(startX, startY, endX, endY, channelX, radius int) string {
	var path strings.Builder

	goingDown := endY > startY
	goingLeft := endX < channelX

	path.WriteString(fmt.Sprintf("M%d,%d", startX, startY))

	// Segment 1: Horizontal from start to channel
	if channelX-startX > radius*2 {
		path.WriteString(fmt.Sprintf(" H%d", channelX-radius))
		// Round corner into vertical
		if goingDown {
			path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", channelX, startY, channelX, startY+radius))
		} else {
			path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", channelX, startY, channelX, startY-radius))
		}
	} else {
		path.WriteString(fmt.Sprintf(" H%d", channelX))
	}

	// Segment 2: Vertical from startY to endY
	if abs(endY-startY) > radius*2 {
		if goingDown {
			path.WriteString(fmt.Sprintf(" V%d", endY-radius))
		} else {
			path.WriteString(fmt.Sprintf(" V%d", endY+radius))
		}
		// Round corner into final horizontal
		if goingLeft {
			path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", channelX, endY, channelX-radius, endY))
		} else {
			path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", channelX, endY, channelX+radius, endY))
		}
	} else {
		path.WriteString(fmt.Sprintf(" V%d", endY))
	}

	// Segment 3: Horizontal to target
	path.WriteString(fmt.Sprintf(" H%d", endX))

	return path.String()
}

// abs returns the absolute value of an integer.
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// min returns the smaller of two integers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// max returns the larger of two integers.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
