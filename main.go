package main

import (
	"aoc_2026/internal/common"
	"aoc_2026/internal/day1"
	"aoc_2026/internal/day2"
	"aoc_2026/internal/day3"
	"aoc_2026/internal/day4"
	"aoc_2026/internal/day5"
	"aoc_2026/internal/day6"
	"aoc_2026/internal/day7"
	"aoc_2026/internal/day8"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"
)

var solutions = map[common.AOCSolutionID]common.AOCSolutionFunc{
	{Year: 2026, Day: 1, Part: 1}: day1.Part1,
	{Year: 2026, Day: 1, Part: 2}: day1.Part2,
	{Year: 2026, Day: 2, Part: 1}: day2.Part1,
	{Year: 2026, Day: 2, Part: 2}: day2.Part2,
	{Year: 2026, Day: 3, Part: 1}: day3.Part1,
	{Year: 2026, Day: 3, Part: 2}: day3.Part2,
	{Year: 2026, Day: 4, Part: 1}: day4.Part1,
	{Year: 2026, Day: 4, Part: 2}: day4.Part2,
	{Year: 2026, Day: 5, Part: 1}: day5.Part1,
	{Year: 2026, Day: 5, Part: 2}: day5.Part2,
	{Year: 2026, Day: 6, Part: 1}: day6.Part1,
	{Year: 2026, Day: 6, Part: 2}: day6.Part2,
	{Year: 2026, Day: 7, Part: 1}: day7.Part1,
	{Year: 2026, Day: 7, Part: 2}: day7.Part2,
	{Year: 2026, Day: 8, Part: 1}: day8.Part1,
	{Year: 2026, Day: 8, Part: 2}: day8.Part2,
}

var day, part int
var runSet = flag.NewFlagSet("run", flag.ExitOnError)

func init() {
	runSet.IntVar(&day, "day", 0, "Day to run")
	runSet.IntVar(&part, "part", 0, "Part to run")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s [run|list]\n", os.Args[0])
		os.Exit(1)
	}

	switch strings.ToLower(os.Args[1]) {
	case "list":
		listCmd()
	case "run":
		runCmd()
	default:
		fmt.Printf("Usage: %s [run|list]", os.Args[0])
		os.Exit(1)
	}

}

func listCmd() {
	solutionsSlice := common.AOCSolutionIDSlice(slices.Collect(maps.Keys(solutions)))
	sort.Sort(solutionsSlice)

	fmt.Printf("Available solutions:\n")
	for _, id := range solutionsSlice {
		fmt.Printf("\t%s\n", id)
	}

	os.Exit(0)
}

func runCmd() {
	err := runSet.Parse(os.Args[2:])
	switch {
	case errors.Is(err, flag.ErrHelp):
		os.Exit(0)
	case err != nil:
		fmt.Printf("Could not parse flags: %s\n", err)
		os.Exit(1)
	}

	switch {
	case day < 1, day > 12:
		fmt.Printf("day must be between 1 and 12\n")
		os.Exit(1)
	case part < 1, part > 2:
		fmt.Printf("part must be 1 or 2\n")
		os.Exit(1)
	}

	id := common.AOCSolutionID{Year: 2026, Day: day, Part: part}
	solutionFunc, ok := solutions[id]

	if !ok {
		fmt.Printf("Solution %s does not exist\n", id)
		os.Exit(1)
	}

	sessionID, ok := os.LookupEnv("AOC_SESSION")
	if !ok {
		fmt.Printf("Environment Variable AOC_SESSION must be set")
		os.Exit(1)
	}

	by, err := common.GetData(id, sessionID)
	if err != nil {
		fmt.Printf("Failed to fetch input for problem %s: %s\n", id, err)
		os.Exit(1)
	}

	sol, err := solutionFunc(by)
	if err != nil {
		fmt.Printf("Failed to run solution: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("Solution: %s", sol)
}
