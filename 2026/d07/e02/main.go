package main

import (
	"adventofcode/utils/coords/coords2d"
	"adventofcode/utils/files"
	"fmt"
	"math"
	"os"
	"strings"
)

func eliminate(matrix [][]float64, n int) {
	const eps = 1e-9
	row := 0

	for col := 0; col < n && row < len(matrix); col++ {
		pivot := row
		for i := row + 1; i < len(matrix); i++ {
			if math.Abs(matrix[i][col]) > math.Abs(matrix[pivot][col]) {
				pivot = i
			}
		}
		if math.Abs(matrix[pivot][col]) < eps {
			continue
		}
		matrix[row], matrix[pivot] = matrix[pivot], matrix[row]
		div := matrix[row][col]
		for j := col; j < n+2; j++ {
			matrix[row][j] /= div
		}
		for i := range matrix {
			if i == row {
				continue
			}
			factor := matrix[i][col]
			if math.Abs(factor) < eps {
				continue
			}
			for j := col; j < n+2; j++ {
				matrix[i][j] -= factor * matrix[row][j]
			}
		}
		row++
	}
}

func buildMatrix(lines []string) ([][]float64, map[string]int) {
	indices := make(map[string]int)

	// Assign each location a column index.
	for _, line := range lines {
		fields := strings.Fields(line)

		labels := []string{fields[0]}
		switch fields[2] {
		case "at":
		case "between":
			labels = append(labels, fields[3], fields[5])
		default:
			labels = append(labels, fields[4])
		}

		for _, label := range labels {
			if _, exists := indices[label]; !exists {
				indices[label] = len(indices)
			}
		}
	}

	n := len(indices)
	matrix := make([][]float64, 0, len(lines))

	for _, line := range lines {
		row := make([]float64, n+2)
		var a, b, c string
		var x, y int

		if strings.Contains(line, "is at") {
			fmt.Sscanf(line, "%s is at %d,%d", &a, &x, &y)
			row[indices[a]] = 1
			row[n] = float64(x)
			row[n+1] = float64(y)
		} else if strings.Contains(line, "is between") {
			fmt.Sscanf(line, "%s is between %s and %s", &a, &b, &c)
			row[indices[a]] = 2
			row[indices[b]] = -1
			row[indices[c]] = -1
		} else {
			fmt.Sscanf(line, "%s is %d,%d from %s", &a, &x, &y, &b)
			row[indices[a]] = 1
			row[indices[b]] = -1
			row[n] = float64(x)
			row[n+1] = float64(y)
		}

		matrix = append(matrix, row)
	}

	return matrix, indices
}

func extract(matrix [][]float64, n, target int) coords2d.Coords2d {
	for _, row := range matrix {
		if math.Abs(row[target]-1) < 1e-9 {
			return coords2d.Coords2d{
				X: int(math.Round(row[n])),
				Y: int(math.Round(row[n+1])),
			}
		}
	}
	panic("No solution found")
}

func main() {
	data := strings.TrimSpace(string(files.ReadFile(os.Args[1])))
	lines := strings.Split(data, "\n")
	matrix, indices := buildMatrix(lines)
	n := len(indices)
	eliminate(matrix, n)
	fmt.Println(extract(matrix, n, indices["X"]))
}
