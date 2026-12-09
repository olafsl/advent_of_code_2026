package main

import (
	"fmt"
	"log"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"advent_of_code_2026/input"
)

func main() {
	connectionStrings, err := input.ReadLines()
	if err != nil {
		log.Fatal(err)
	}

	timeStart := time.Now()
	fmt.Println("Part 1:", Part1(connectionStrings))
	fmt.Println("Part 1 took:", time.Since(timeStart))
	timeStart = time.Now()
	fmt.Println("Part 2:", Part2(connectionStrings))
	fmt.Println("Part 2 took:", time.Since(timeStart))
}

func createLightsMapping(connectionStrings []string) map[int][]int {
	lights := make(map[int][]int)

	for _, connectionstring := range connectionStrings {
		lightStr, connections, _ := strings.Cut(connectionstring, "-")
		light, _ := strconv.Atoi(lightStr)

		for _, connectedLightId := range strings.Split(connections, ",") {
			connectedLight, _ := strconv.Atoi(connectedLightId)
			lights[light] = append(lights[light], connectedLight)
			lights[connectedLight] = append(lights[connectedLight], light)
			slices.Sort(lights[light])
			slices.Sort(lights[connectedLight])
		}
	}
	return lights
}

func SliceOverlapAndPop(list1 []int, list2 []int, nr int) int {
	return slices.DeleteFunc(list1, func(n int) bool {
		return !slices.Contains(list2, n) || n == nr
	})[0]
}

func SliceDifference(list []int, nr1 int, nr2 int) []int {
	return slices.DeleteFunc(list, func(n int) bool {
		return n == nr1 || n == nr2
	})
}

func Part1(connectionStrings []string) int {
	lights := createLightsMapping(connectionStrings)

	length := int(math.Sqrt(float64(len(lights))))
	middle := (length / 2) + 1

	off_diagonal := []int{}
	diagonal := 0
	for light, connections := range lights {
		if len(connections) == 2 {
			diagonal = light
			off_diagonal = []int{connections[0], connections[1]}
			break
		}
	}

	for i := 2; i <= middle; i++ {
		diagonal = SliceOverlapAndPop(lights[off_diagonal[0]], lights[off_diagonal[1]], diagonal)
		off_diagonal = SliceDifference(lights[diagonal], off_diagonal[0], off_diagonal[1])
	}

	return diagonal
}

func Part2(connectionStrings []string) int {
	lights := createLightsMapping(connectionStrings)

	length := int(math.Sqrt(float64(len(lights))))

	grid := [][]int{}

	for range length {
		row := make([]int, length)
		grid = append(grid, row)
	}

	for light, connections := range lights {
		if len(connections) == 2 {
			grid[0][0] = light
			bordering := lights[light]
			grid[1][0] = bordering[0]
			grid[0][1] = bordering[1]

		}
	}

	sides := maps.Clone(lights)
	maps.DeleteFunc(sides, func(i int, connections []int) bool {
		return len(connections) == 4
	})

	side_ids := []int{}

	for id := range sides {
		side_ids = append(side_ids, id)
	}

	for i := range sides {
		sides[i] = slices.DeleteFunc(sides[i], func(n int) bool {
			return !slices.Contains(side_ids, n)
		})
	}

	for i := 2; i <= length; i++ {
		id1 := grid[0][i-1]
		id2 := grid[0][i-2]
		fmt.Println(id1, id2)

	}
	// 	previous := grid[0][i-2]
	// 	bordering := grid[0][i-1]

	// 	for y := 0; y <= i; y++ {
	// 		x := i - y
	// 		fmt.Println("Loop iteration with x, y, i: ", x, y, i)
	// 		fmt.Println(grid)

	// 		if y == 0 {
	// 			list := lights[grid[y][x-1]]
	// 			other_side := grid[y][x-2]
	// 			for _, i := range list {
	// 				if len(lights[i]) < 4 && i != other_side {
	// 					fmt.Println("Correct for ", x, y, "Id: ", i)
	// 					grid[y][x] = i
	// 				}
	// 			}
	// 		} else if x == 0 {
	// 			list := lights[grid[y-1][x]]
	// 			other_side := grid[y-2][x]
	// 			for _, i := range list {
	// 				if len(lights[i]) < 4 && i != other_side {
	// 					fmt.Println("Correct for ", x, y, "Id: ", i)

	// 					grid[y][x] = i
	// 				}
	// 			}

	// 		} else {
	// 			list1 := lights[grid[y-1][x]]
	// 			list2 := lights[grid[y][x-1]]
	// 			other_side := grid[y-1][x-1]

	// 			fmt.Println("List1", list1)
	// 			fmt.Println("List2", list2)
	// 			fmt.Println("Other", other_side)

	// 			for _, i1 := range list1 {
	// 				for _, i2 := range list2 {
	// 					if i1 == i2 && i2 != other_side {
	// 						fmt.Println("Other", other_side)
	// 						fmt.Println("i2", i2)

	// 						fmt.Println("Correct for ", x, y, "Id: ", i2)

	// 						lights[x][y] = i2
	// 						if x == y && x == middle {
	// 							return lights[x][y]
	// 						}

	// 					}
	// 				}
	// 			}
	// 		}

	// 	}
	// }

	return 0
}

func Part2b(connectionStrings []string) int {
	// lights := createLightsMapping(connectionStrings)

	// length := int(math.Sqrt(float64(len(lights))))
	// middle := (length / 2)

	// grid := [][]int{}
	// for range length {
	// 	row := make([]int, length)
	// 	grid = append(grid, row)
	// }

	// off_diagonal := []int{}
	// diagonal := 0
	// for light, connections := range lights {
	// 	if len(connections) == 2 {
	// 		diagonal = light
	// 		off_diagonal = []int{connections[0], connections[1]}
	// 		break
	// 	}
	// }

	// // // fmt.Println(lights)
	// // // fmt.Println(grid)
	// // fmt.Println(length, middle)
	// // fmt.Println("Loop start")

	// // for i := 1; i <= middle; i++ {
	// // 	list1 := slices.Clone(lights[off_diagonal[0]])
	// // 	list2 := slices.Clone(lights[off_diagonal[1]])
	// // 	fmt.Println(diagonal, lights[diagonal])
	// // 	fmt.Println(off_diagonal[0], lights[off_diagonal[0]])
	// // 	fmt.Println(off_diagonal[1], lights[off_diagonal[1]])

	// // 	list1 = slices.DeleteFunc(list1, func(n int) bool {
	// // 		return !slices.Contains(list2, n) || n == diagonal
	// // 	})
	// // 	fmt.Println("New list", list1)

	// // 	fmt.Println("New diagonal", list1[0])
	// // 	diagonal = list1[0]
	// // 	diagonal_list := slices.Clone(lights[diagonal])
	// // 	off_diagonal = slices.DeleteFunc(diagonal_list, func(n int) bool {
	// // 		return n == off_diagonal[0] || n == off_diagonal[1]
	// // 	})

	// // 	fmt.Println("Close loop", i, "Diagonal: ", diagonal)
	// // 	// for _, i1 := range list1 {
	// // 	// 	for _, i2 := range list2 {

	// // 	// 		fmt.Println("i1: ", i1, "i2: ", i2)

	// // 	// 		if i1 == i2 && i2 != diagonal {
	// // 	// 			fmt.Println("Check succeeded", i1, i2)
	// // 	// 			diagonal = i2
	// // 	// 			new_list := lights[diagonal]

	// // 	// 			new_list = slices.DeleteFunc(new_list, func(n int) bool {
	// // 	// 				return n == i1 || n == i2
	// // 	// 			})
	// // 	// 			off_diagonal = new_list

	// // 	// 		}
	// // 	// 	}
	// // 	// }
	// // }

	// for i := 2; i <= length; i++ {
	// 	for y := 0; y <= i; y++ {
	// 		x := i - y
	// 		fmt.Println("Loop iteration with x, y, i: ", x, y, i)
	// 		fmt.Println(grid)

	// 		if y == 0 {
	// 			list := lights[grid[y][x-1]]
	// 			other_side := grid[y][x-2]
	// 			for _, i := range list {
	// 				if len(lights[i]) < 4 && i != other_side {
	// 					fmt.Println("Correct for ", x, y, "Id: ", i)
	// 					grid[y][x] = i
	// 				}
	// 			}
	// 		} else if x == 0 {
	// 			list := lights[grid[y-1][x]]
	// 			other_side := grid[y-2][x]
	// 			for _, i := range list {
	// 				if len(lights[i]) < 4 && i != other_side {
	// 					fmt.Println("Correct for ", x, y, "Id: ", i)

	// 					grid[y][x] = i
	// 				}
	// 			}

	// 		} else {
	// 			list1 := lights[grid[y-1][x]]
	// 			list2 := lights[grid[y][x-1]]
	// 			other_side := grid[y-1][x-1]

	// 			fmt.Println("List1", list1)
	// 			fmt.Println("List2", list2)
	// 			fmt.Println("Other", other_side)

	// 			for _, i1 := range list1 {
	// 				for _, i2 := range list2 {
	// 					if i1 == i2 && i2 != other_side {
	// 						fmt.Println("Other", other_side)
	// 						fmt.Println("i2", i2)

	// 						fmt.Println("Correct for ", x, y, "Id: ", i2)

	// 						lights[x][y] = i2
	// 						if x == y && x == middle {
	// 							return lights[x][y]
	// 						}

	// 					}
	// 				}
	// 			}
	// 		}

	// 	}
	// }

	return 0
}
