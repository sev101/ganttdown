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
	minNudgeDistance   int
	minExitOffset     int // Minimum horizontal distance before first vertical turn
}

// classifyRoute determines the routing strategy needed for a dependency
func classifyRoute(from, to *taskPosition) int {
	horizontalGap := to.barX - (from.barX + from.barWidth)
	rowDiff := to.rowIndex - from.rowIndex

	// Same row with enough space: direct horizontal
	if rowDiff == 0 && horizontalGap > 30 {
		return routeDirect
	}

	// Long distance: spans 4 or more rows
	if abs(rowDiff) >= 4 {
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
		channelSpacing:    26, // Space between parallel lines (was 15)
		cornerRadius:      5,  // Smooth rounded corners
		minNudgeDistance:   20, // Minimum separation for nudged lines (was 12)
		minExitOffset:     18, // Minimum horizontal run before vertical turn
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

	// Tighten slightly for dense diagrams (but stay above old baseline of 15)
	if density > 1.5 {
		config.baseHorizontalGap = 22
		config.channelSpacing = 22
		config.verticalGap = 14
	}

	// Very dense: widen again
	if density > 2.5 {
		config.baseHorizontalGap = 28
		config.channelSpacing = 28
		config.verticalGap = 18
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
	// Use 60% of bar height for connections (keeping them centralized)
	usableHeight := int(float64(from.barHeight) * 0.6)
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

// allocateEntryPoints distributes entry Y positions on the left edge of a target bar.
// The router will decide at plan time whether to use left-entry or top-entry.
func allocateEntryPoints(routes []*routePlan) {
	if len(routes) == 0 {
		return
	}

	sort.Slice(routes, func(i, j int) bool {
		return routes[i].from.rowIndex < routes[j].from.rowIndex
	})

	to := routes[0].to
	usableHeight := int(float64(to.barHeight) * 0.6)
	startY := to.barY + (to.barHeight-usableHeight)/2

	if len(routes) == 1 {
		routes[0].entryY = to.barY + to.barHeight/2
		return
	}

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
	return g.findBestChannelExcluding(minY, maxY, preferredX, allTasks, config, nil, nil)
}

// findBestChannelExcluding finds the best X position, optionally skipping
// specific task bars (source/target) from collision detection.
func (g *channelGrid) findBestChannelExcluding(minY, maxY, preferredX int, allTasks map[int]*taskPosition, config spacingConfig, excludeA, excludeB *taskPosition) int {
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	// Build filtered task map excluding source and target bars
	filteredTasks := allTasks
	if excludeA != nil || excludeB != nil {
		filteredTasks = make(map[int]*taskPosition, len(allTasks))
		for id, pos := range allTasks {
			if pos == excludeA || pos == excludeB {
				continue
			}
			filteredTasks[id] = pos
		}
	}

	// Generate candidate positions
	candidates := g.generateCandidates(preferredX, 25, config.channelSpacing)

	bestScore := -999999
	bestX := -1
	found := false

	for _, x := range candidates {
		if g.isBlockedByTask(x, minY, maxY, filteredTasks) {
			continue
		}

		score := g.scoreChannel(x, minY, maxY, preferredX, config)
		if score > bestScore {
			bestScore = score
			bestX = x
			found = true
		}
	}

	// If all candidates were blocked, search further right until clear
	if !found {
		bestX = preferredX
		for step := 1; step <= 50; step++ {
			x := preferredX + step*config.channelSpacing
			if !g.isBlockedByTask(x, minY, maxY, filteredTasks) {
				bestX = x
				break
			}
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
	hPadding := 12 // Horizontal clearance around task bars
	vPadding := 16 // Vertical clearance (aggressive to prevent near-misses)

	for _, task := range allTasks {
		// Check horizontal overlap (line X is within task horizontal range plus padding)
		if x >= task.barX-hPadding && x <= task.barX+task.barWidth+hPadding {
			// Check vertical overlap
			taskMinY := task.barY - vPadding
			taskMaxY := task.barY + task.barHeight + vPadding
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

	// Create initial route plans (downward-only: skip upward dependencies)
	for i, dep := range deps {
		if dep.from == nil || dep.to == nil {
			continue
		}

		// Only render downward or same-row dependencies.
		// Upward connectors cause most visual chaos in Gantt charts.
		if dep.to.rowIndex < dep.from.rowIndex {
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
		right := pos.barX + pos.barWidth
		if right > maxX {
			maxX = right
		}
	}
	minX = minX - config.baseHorizontalGap*4
	if minX < 0 {
		minX = 0
	}
	maxX = maxX + 200
	grid := newChannelGrid(minX, maxX, config.channelSpacing)

	// Plan routes in priority order
	for i, route := range routes {
		planRoute(route, grid, positions, config, i)
	}

	return routes
}

// planRoute creates a clean L-shaped connector following industry-standard Gantt chart conventions:
// source right edge → short horizontal stub → vertical drop in the row gap → horizontal into target left edge.
// Always enters the target from the left side.
func planRoute(route *routePlan, grid *channelGrid, allTasks map[int]*taskPosition, config spacingConfig, routeIdx int) {
	const arrowInset = 5

	startX := route.from.barX + route.from.barWidth
	endX := route.to.barX - arrowInset

	// Same row, clear horizontal gap → direct horizontal line
	if route.routeType == routeDirect {
		midY := (route.exitY + route.entryY) / 2
		route.segments = []routeSegment{
			{x1: startX, y1: midY, x2: endX, y2: midY, direction: "horizontal"},
		}
		return
	}

	// ---- Simple L-shape router (always left-entry) ----
	// The vertical channel sits in the gap between source end and target start.
	// Preferred: midpoint between source right edge and target left edge.
	// Fallback: just past the source bar with a small offset.
	midGap := (startX + endX) / 2
	preferredX := startX + 12 // Small stub from source
	if midGap > preferredX && midGap < endX {
		preferredX = midGap
	}

	// Clamp preferred to stay left of target
	if preferredX > endX-8 {
		preferredX = endX - 8
	}
	// But never go left of source end
	if preferredX < startX+8 {
		preferredX = startX + 8
	}

	// Y range: from source exit to target entry
	var minY, maxY int
	if route.exitY < route.entryY {
		minY, maxY = route.exitY, route.entryY
	} else {
		minY, maxY = route.entryY, route.exitY
	}

	// Find best channel, excluding source and target bars from collision check
	channelX := grid.findBestChannelExcluding(minY, maxY, preferredX, allTasks, config, route.from, route.to)

	// Keep channel between source end and target start when possible
	if channelX < startX+8 {
		channelX = startX + 8
	}
	if channelX > endX-8 {
		channelX = endX - 8
	}

	// L-shape: H stub → V drop → H into target left
	route.segments = []routeSegment{
		{x1: startX, y1: route.exitY, x2: channelX, y2: route.exitY, direction: "horizontal"},
		{x1: channelX, y1: route.exitY, x2: channelX, y2: route.entryY, direction: "vertical"},
		{x1: channelX, y1: route.entryY, x2: endX, y2: route.entryY, direction: "horizontal"},
	}

	grid.markUsed(channelX, minY, maxY, routeIdx)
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

	// Apply colors only to routes that participate in crossings
	for i, route := range routes {
		if _, hasCrossing := crossesMap[i]; hasCrossing {
			colorIdx := routeColors[i]
			route.color = crossingColors[colorIdx]
		}
		// Routes without crossings keep color="" so they use the default ArrowColor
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
		RowHeight:      56,
		RowPadding:     12,
		PixelsPerDay:   30,
		SectionPadding: 20,

		PendingColor:    "#3B82F6", // Blue
		InProgressColor: "#F59E0B", // Amber
		CompletedColor:  "#10B981", // Emerald
		OverdueColor:    "#EF4444", // Red
		GridColor:       "#E0E0E0",
		TextColor:       "#333333",
		SectionColor:    "#666666",
		HeaderBgColor:   "#F5F5F5",
		TodayColor:      "#FF6B6B", // Coral red
		ArrowColor:      "rgba(0,0,0,0.22)", // Subtle guide wire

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

	// Total SVG dimensions -- will be finalized after counting corridor routes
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

	svgWidth := r.LeftMargin + chartWidth + 60 // Extra right margin for connector trunk lines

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
    <filter id="barShadow" x="-10%%" y="-10%%" width="120%%" height="120%%">
      <feDropShadow dx="0" dy="1" stdDeviation="1.5" flood-opacity="0.12"/>
    </filter>
    <style type="text/css">
      .title { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 22px; font-weight: 600; fill: %s; }
      .section { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 14px; font-weight: 600; fill: %s; }
      .task-label { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 14px; font-weight: 500; fill: %s; }
      .task-id { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 11px; fill: #6B7280; font-weight: 600; }
      .assignee { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 12px; fill: #6B7280; }
      .timeline-label { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 10px; fill: %s; text-anchor: middle; }
      .grid-line { stroke: rgba(0,0,0,0.05); stroke-width: 1; }
      .grid-line-month { stroke: rgba(0,0,0,0.10); stroke-width: 1; }
      .section-line { stroke: %s; stroke-width: 2; }
      .task-bar { rx: 6; ry: 6; filter: url(#barShadow); }
      .task-bar-pending { fill: %s; }
      .task-bar-in-progress { fill: %s; }
      .task-bar-completed { fill: %s; }
      .task-bar-overdue { fill: %s; }
      .bar-text { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 10px; fill: white; text-anchor: middle; font-weight: 500; }
      .today-line { stroke: %s; stroke-width: 2; stroke-dasharray: 6,4; }
      .today-label { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; font-size: 9px; fill: %s; text-anchor: middle; font-weight: 500; }
      .dependency-line { stroke: rgba(0,0,0,0.22); stroke-width: 1; fill: none; }
    </style>
  </defs>
`, r.TextColor, r.SectionColor, r.TextColor,
		r.TextColor, r.GridColor,
		r.PendingColor, r.InProgressColor, r.CompletedColor, r.OverdueColor,
		r.TodayColor, r.TodayColor)
}

// writeMarkers outputs SVG marker definitions for arrows.
func (r *SVGRenderer) writeMarkers(w io.Writer) {
	fmt.Fprintf(w, `  <defs>
`)
	// Default arrowhead (small, subtle)
	fmt.Fprintf(w, `    <marker id="arrow" markerWidth="5" markerHeight="4" refX="4" refY="2" orient="auto" markerUnits="strokeWidth">
      <path d="M0,0 L5,2 L0,4 L1.2,2 Z" fill="%s" opacity="0.7"/>
    </marker>
`, r.ArrowColor)

	// Color-specific arrowheads for crossing differentiation
	for _, color := range crossingColors {
		colorID := strings.TrimPrefix(color, "#")
		fmt.Fprintf(w, `    <marker id="arrow-%s" markerWidth="5" markerHeight="4" refX="4" refY="2" orient="auto" markerUnits="strokeWidth">
      <path d="M0,0 L5,2 L0,4 L1.2,2 Z" fill="%s" opacity="0.7"/>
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

// drawGridLines draws subtle vertical grid lines (first of month + bi-weekly Mondays).
func (r *SVGRenderer) drawGridLines(w io.Writer, startDate, endDate time.Time, chartHeight int) {
	current := startDate
	weekCount := 0
	for !current.After(endDate) {
		dayOffset := int(current.Sub(startDate).Hours() / 24)
		x := r.LeftMargin + dayOffset*r.PixelsPerDay

		if current.Day() == 1 {
			// First of month: slightly stronger line
			fmt.Fprintf(w, `  <line x1="%d" y1="%d" x2="%d" y2="%d" class="grid-line-month"/>
`, x, r.TopMargin, x, chartHeight)
		} else if current.Weekday() == time.Monday {
			// Bi-weekly Monday lines
			if weekCount%2 == 0 {
				fmt.Fprintf(w, `  <line x1="%d" y1="%d" x2="%d" y2="%d" class="grid-line"/>
`, x, r.TopMargin, x, chartHeight)
			}
			weekCount++
		}

		current = current.AddDate(0, 0, 1)
	}
}

// drawTodayMarker draws a vertical line for today's date.
func (r *SVGRenderer) drawTodayMarker(w io.Writer, startDate, endDate time.Time, chartHeight int) {
	// Compare calendar dates without time zone offsets or daylight saving shifts.
	calendarDay := func(t time.Time) time.Time {
		year, month, day := t.Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	today := calendarDay(r.Now)
	startDate = calendarDay(startDate)
	endDate = calendarDay(endDate)

	// Only draw if today is within the chart range
	if today.Before(startDate) || today.After(endDate) {
		return
	}

	dayOffset := int(today.Sub(startDate).Hours() / 24)
	x := r.LeftMargin + dayOffset*r.PixelsPerDay + r.PixelsPerDay/2

	// Draw a light band behind the line
	fmt.Fprintf(w, `  <rect x="%d" width="6" y="%d" height="%d" fill="rgba(255,107,107,0.08)"/>
`, x-3, r.TopMargin, chartHeight-r.TopMargin)

	// Draw the vertical line over the band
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

	// Task description
	fmt.Fprintf(w, `  <text x="45" y="%d" class="task-label">%s</text>
`, y+r.RowHeight/2+4, html.EscapeString(task.Description))

	// Assignees
	if len(task.Assignees) > 0 {
		assigneeStr := "@" + strings.Join(task.Assignees, ", @")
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

}

// drawDependencyArrows uses the advanced routing engine for clean, optimized connectors.
// Uses channel allocation, crossing detection, nudging, and route prioritization.
func (r *SVGRenderer) drawDependencyArrows(w io.Writer, deps []dependency, allTasks map[int]*taskPosition) {
	if len(deps) == 0 {
		return
	}

	// Sort dependencies for consistent rendering
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].fromID != deps[j].fromID {
			return deps[i].fromID < deps[j].fromID
		}
		return deps[i].toID < deps[j].toID
	})

	// 1. Calculate adaptive spacing based on diagram density
	config := calculateAdaptiveSpacing(len(deps), len(allTasks))

	// 2. Create optimized route plans with channel allocation
	routes := createRoutePlans(deps, allTasks, config)

	// 3. Detect crossings between routes
	crossings := detectCrossings(routes)

	// 4. Assign different colors to crossing routes for visual differentiation
	assignCrossingColors(routes, crossings)

	// 5. Nudge overlapping parallel segments apart
	nudgeOverlappingSegments(routes, config)

	// 6. Render each route individually as an SVG path
	for _, route := range routes {
		if len(route.segments) == 0 {
			continue
		}

		color := route.color
		if color == "" {
			color = r.ArrowColor
		}
		markerRef := "url(#arrow)"
		if color != r.ArrowColor && color != "" {
			colorID := strings.TrimPrefix(color, "#")
			markerRef = fmt.Sprintf("url(#arrow-%s)", colorID)
		}

		path := renderRouteAsPath(route.segments, config.cornerRadius)
		fmt.Fprintf(w, `    <path d="%s" stroke="%s" stroke-width="1" fill="none" marker-end="%s"/>
`, path, color, markerRef)
	}
}

// renderRouteAsPath converts a series of route segments into an SVG path string
// with rounded corners (quadratic Bezier curves) at each junction.
func renderRouteAsPath(segments []routeSegment, radius int) string {
	if len(segments) == 0 {
		return ""
	}

	var path strings.Builder

	// Single segment: straight line
	if len(segments) == 1 {
		seg := segments[0]
		path.WriteString(fmt.Sprintf("M%d,%d", seg.x1, seg.y1))
		if seg.direction == "horizontal" {
			path.WriteString(fmt.Sprintf(" H%d", seg.x2))
		} else {
			path.WriteString(fmt.Sprintf(" V%d", seg.y2))
		}
		return path.String()
	}

	// Start at the beginning of the first segment
	path.WriteString(fmt.Sprintf("M%d,%d", segments[0].x1, segments[0].y1))

	for i := 0; i < len(segments); i++ {
		seg := segments[i]
		isLast := i == len(segments)-1

		if isLast {
			// Last segment: draw straight to end
			if seg.direction == "horizontal" {
				path.WriteString(fmt.Sprintf(" H%d", seg.x2))
			} else {
				path.WriteString(fmt.Sprintf(" V%d", seg.y2))
			}
		} else {
			// Not last: draw to near the junction, then round corner into next segment
			next := segments[i+1]
			r := radius

			// Clamp radius to half the segment length to avoid overshooting
			segLen := segmentLength(seg)
			nextLen := segmentLength(next)
			if r > segLen/2 {
				r = segLen / 2
			}
			if r > nextLen/2 {
				r = nextLen / 2
			}
			if r < 1 {
				r = 1
			}

			// Junction point is at (seg.x2, seg.y2) == (next.x1, next.y1)
			jx, jy := seg.x2, seg.y2

			if seg.direction == "horizontal" {
				// Horizontal segment: draw H to just before junction
				if seg.x2 > seg.x1 {
					path.WriteString(fmt.Sprintf(" H%d", jx-r))
				} else {
					path.WriteString(fmt.Sprintf(" H%d", jx+r))
				}

				// Round corner: Q(junction, junction) to start of next segment offset
				if next.direction == "vertical" {
					if next.y2 > next.y1 {
						path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", jx, jy, jx, jy+r))
					} else {
						path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", jx, jy, jx, jy-r))
					}
				}
			} else {
				// Vertical segment: draw V to just before junction
				if seg.y2 > seg.y1 {
					path.WriteString(fmt.Sprintf(" V%d", jy-r))
				} else {
					path.WriteString(fmt.Sprintf(" V%d", jy+r))
				}

				// Round corner: Q(junction, junction) to start of next segment offset
				if next.direction == "horizontal" {
					if next.x2 > next.x1 {
						path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", jx, jy, jx+r, jy))
					} else {
						path.WriteString(fmt.Sprintf(" Q%d,%d %d,%d", jx, jy, jx-r, jy))
					}
				}
			}
		}
	}

	return path.String()
}

// segmentLength returns the length of a route segment in pixels.
func segmentLength(seg routeSegment) int {
	if seg.direction == "horizontal" {
		return abs(seg.x2 - seg.x1)
	}
	return abs(seg.y2 - seg.y1)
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
