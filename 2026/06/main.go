package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/thechriswalker/advent-of-code/aoc"
)

func main() {
	aoc.Run(2026, 6, solve1, solve2)
}

type Light struct {
	id          int
	connections map[int]bool
}

func (l *Light) String() string {
	return fmt.Sprintf("Light{id: %d, connections: %v}", l.id, l.connections)
}

func (l *Light) IsInternal() bool {
	return len(l.connections) == 4
}

func parseLights(input string) map[int]*Light {
	lights := map[int]*Light{}
	aoc.MapLines(input, func(line string) error {
		idstr, cstr, _ := strings.Cut(line, "-")
		id, err := strconv.Atoi(idstr)
		if err != nil {
			return err
		}
		connections := aoc.ToIntSlice(cstr, ',')
		connectionsMap := map[int]bool{}
		for _, c := range connections {
			connectionsMap[c] = true
		}
		l, ok := lights[id]
		if !ok {
			l = &Light{id: id, connections: connectionsMap}
			lights[id] = l
		} else {
			for c := range connectionsMap {
				l.connections[c] = true
			}
		}
		for _, c := range connections {
			cl, ok := lights[c]
			if !ok {
				cl = &Light{id: c, connections: map[int]bool{id: true}}
				lights[c] = cl
			} else {
				cl.connections[id] = true
			}
		}
		return nil
	})
	return lights
}

// Implement Solution to Problem 1
func solve1(input string) int {
	// the whole thing is a tangle.
	// to find the center, build all the connections.
	// then, because they are ALL connected to neighbours we know that!
	// there are four corners that only have 2 connections.
	// the 3 connections are "edges"
	// the 4 connections are internal.
	// so we can find the outer ring, but finding the corners.
	// we can then discard the outer-ring (removing all connections to it).
	// then we do the same until we only have one left.
	lights := parseLights(input)

	aoc.Debug("LightCount:", len(lights))

	// find all the internal pieces, and cut all their connections.
	for len(lights) > 1 {
		outerRing := []*Light{}
		for _, l := range lights {
			if !l.IsInternal() {
				outerRing = append(outerRing, l)
			}
		}
		for _, l := range outerRing {
			delete(lights, l.id) // remove from the map
			// but also remove from connections.
			for c := range l.connections {
				delete(lights[c].connections, l.id)
			}
		}
	}

	for _, l := range lights {
		return l.id
	}
	return -1
}

var knownCoordinates = map[int]aoc.V2{
	1: aoc.Vec2(47, 30),
	2: aoc.Vec2(29, 59),
	3: aoc.Vec2(56, 35),
}

var unknownID = 2026

func findCorner(lights map[int]*Light) *Light {
	for _, l := range lights {
		if len(l.connections) == 2 {
			return l
		}
	}
	return nil
}

type LightGrid struct {
	c2l map[aoc.V2]int
	l2c map[int]aoc.V2
}

func NewLightGrid(size int) *LightGrid {
	return &LightGrid{
		c2l: make(map[aoc.V2]int, size),
		l2c: make(map[int]aoc.V2, size),
	}
}

func (g *LightGrid) At(v aoc.V2) int {
	id, ok := g.c2l[v]
	if !ok {
		return -1
	}
	return id
}

func (g *LightGrid) Set(v aoc.V2, id int) {
	g.c2l[v] = id
	g.l2c[id] = v
}

func (g *LightGrid) Get(id int) aoc.V2 {
	return g.l2c[id]
}

func (g *LightGrid) Print() {
	if aoc.IsDebug() {
		p := aoc.NewSparseByteGrid('.')
		for l, v := range g.l2c {
			switch l {
			case 1, 2, 3:
				p.Setv(v, '0'+byte(l))
			case unknownID:
				p.Setv(v, '*')
			default:
				p.Setv(v, '#')
			}
		}
		aoc.PrintByteGridC(p, map[byte]aoc.Color{'#': aoc.BoldCyan, '1': aoc.BoldYellow, '2': aoc.BoldYellow, '3': aoc.BoldYellow, '*': aoc.BoldRed})
	}
}

// Implement Solution to Problem 2
func solve2(input string) string {
	// from the previous problem we know how many lights there are (so how big the grid is)
	// and we know the ID of the center light.
	// not sure that helps...

	lights := parseLights(input)
	//allLights := maps.Clone(lights)

	// it is a square grid, so we know the size.
	size := int(math.Sqrt(float64(len(lights))))

	// we now need to make a grid for these lights in "some" direction.
	// then find 1,2,3 and see if we can flip to coordinates.
	// we don't need to scale, but we may need to "translate" the grid.
	// then we flip the unknown ID the same.
	// we have to start with A corner, and we will us that and it's directions to build the grid.
	// maybe we get it right.
	//first := findCorner(lights)
	// we fix it to make the orientation correct.
	first := lights[1574]
	second := lights[241]
	third := lights[1665]

	delete(lights, first.id)
	delete(lights, second.id)
	delete(lights, third.id)

	// we only need to know the coordinates of each "light"
	// but also we need to find lights by coordinate.
	grid := NewLightGrid(len(lights))
	grid.Set(aoc.Vec2(0, 0), first.id)
	grid.Set(aoc.Vec2(1, 0), second.id)
	grid.Set(aoc.Vec2(0, 1), third.id)

	defer func() {
		if r := recover(); r != nil {
			grid.Print()
			aoc.Debugf("lights: %v", lights)
			panic(r)
		}
	}()

	up := aoc.Vec2(0, -1)
	left := aoc.Vec2(-1, 0)
	findNext := func(p aoc.V2) *Light {
		// we look above and left of the current position.
		above := grid.At(p.Add(up))
		left := grid.At(p.Add(left))
		//aoc.Debugf("looking for %v, above: %d, left: %d", p, above, left)
		either := p.X == 0 || p.Y == 0 || p.X == size-1 || p.Y == size-1
		for _, l := range lights {
			ca := l.connections[above]
			cl := l.connections[left]
			if either && (ca || cl) && len(l.connections) < 4 {
				delete(lights, l.id)
				return l
			}
			if !either && ca && cl {
				delete(lights, l.id)
				return l
			}
		}
		panic("no light found!")
	}

	// which means we run in increasing `i` where i is the x offset from the first corner.
	// we find (x,0), then (x-1,1) ... (0, x). which all "should" be unique enough to be found.
	// this will give us "half" of the grid.
	for i := 2; i < size; i++ {
		// find (i,0) and (0,i) - edges.
		for x := 0; x <= i; x++ {
			pos := aoc.Vec2(x, i-x)
			light := findNext(pos)
			//aoc.Debugf("found light %v at %v", light, pos)
			grid.Set(pos, light.id)
		}
	}
	// now the other half, but we still need to fill in
	for i := 1; i < size-1; i++ {
		// size = 3
		// 1,2, 2,1
		// 2,2

		// size = 4
		// 1,3, 2,2, 3,1
		// 2,3, 3,2
		// 3,3
		for j := 0; j <= size-1-i; j++ {
			pos := aoc.Vec2(i+j, size-1-j)
			light := findNext(pos)
			//aoc.Debugf("found light %v at %v i: %d, j: %d", light, pos, i, j)

			grid.Set(pos, light.id)
		}
	}
	// final corner
	final := findCorner(lights)
	grid.Set(aoc.Vec2(size-1, size-1), final.id)

	// OK now the hard part...
	grid.Print()

	// find the coordinates of 1,2,3
	l1, l2, l3 := grid.Get(1), grid.Get(2), grid.Get(3)
	aoc.Debugf("l1: %v, l2: %v, l3: %v", l1, l2, l3)

	// we find the pin l1 to

	knownVector_1_2 := knownCoordinates[2].Sub(knownCoordinates[1])
	knownVector_1_3 := knownCoordinates[3].Sub(knownCoordinates[1])
	knownVector_3_2 := knownCoordinates[2].Sub(knownCoordinates[3])

	aoc.Debugf("knownVector_1_2: %v, knownVector_1_3: %v, knownVector_3_2: %v", knownVector_1_2, knownVector_1_3, knownVector_3_2)

	actualVector_1_2 := l2.Sub(l1)
	actualVector_1_3 := l3.Sub(l1)
	actualVector_3_2 := l2.Sub(l3)
	aoc.Debugf("actualVector_1_2: %v, actualVector_1_3: %v, actualVector_3_2: %v", actualVector_1_2, actualVector_1_3, actualVector_3_2)

	// we need to compare the vectors to find the transform.
	// screw it, lets do it by eye...
	aoc.Debugf("0,0: %v, 1,0: %v, 0,1: %v", grid.At(aoc.Vec2(0, 0)), grid.At(aoc.Vec2(1, 0)), grid.At(aoc.Vec2(0, 1)))

	unknownPos := grid.Get(unknownID)

	// and we add the offset from a known point.
	offset1 := knownCoordinates[1].Sub(l1)
	offset2 := knownCoordinates[2].Sub(l2)
	offset3 := knownCoordinates[3].Sub(l3)
	finalPos := unknownPos.Add(offset1)

	aoc.Debugf("unknownID: %d, unknownPos: %v, offsets: (%v, %v, %v), finalPos: %v", unknownID, unknownPos, offset1, offset2, offset3, finalPos)

	aoc.Debug("---------------")
	if aoc.IsDebug() {
		// lets make a sparse grid of the known points.
		k := aoc.NewSparseByteGrid('#')
		k.Set(finalPos.X, finalPos.Y, '*')
		for id, v := range knownCoordinates {
			k.Setv(v, '0'+byte(id))
		}
		aoc.PrintByteGridC(k, map[byte]aoc.Color{'#': aoc.BoldCyan, '1': aoc.BoldYellow, '2': aoc.BoldYellow, '3': aoc.BoldYellow, '*': aoc.BoldRed})
		minx, miny, _, _ := k.Bounds()
		aoc.Debug("bounds", minx, miny)
	}
	return fmt.Sprintf("%d,%d", finalPos.X, finalPos.Y)
}
