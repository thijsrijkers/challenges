package main

import (
	"fmt"
	"strings"
)

func main() {
	const colors = "roygbv"
	pos, total := 0, 0 
	var counts [6]int
	for _, c := range road {
		target := strings.IndexRune(colors, c)
		counts[target]++
		d := (target - pos + 6) % 6
		if d == 0 {
			d = 6
		}
		total += d
		pos = target
	}
	fmt.Println("Part 1:", total)

	pos, total = 0, 0
	for range road {
		for d := 6; d >= 1; d-- {
			target := (pos + d) % 6
			if counts[target] > 0 {
				counts[target]--
				total += d
				pos = target
				break
			}
		}
	}
	fmt.Println("Part 2:", total)
}

var road = "googgrgorgvogbbgvgrgbogrvrbgogrgbvgovorbggogrvgvorogroogrorggovvbrggobogogoorovorgoovoooorvgvgbbovggbgrrggorgvorrbrvogrbgbrrobvvggbogoggrbgooggbvrborgvogbbobboogooororrggoobbrooogovggbgovgooobooggobrvobgoovvgbogboovvggogoggboobggobrobgrroobovrbvborbogovvroogbggvbbbggovobgbbrrvrbvvoovbgbgbggobvbbgggbrgogoroooooovrrgbrobggvroggbggorogbrgrogooroggbvorgggbvvorggoboooboogrvggggbovogvvbggrgovgggggvrrgoovgrrrbvvrggovgggoggbobborgvvgogrgoogogroovgggrgggoorgvogrgovgoggrggrgvooggoovobbgbbvvovgvbgbrovorogvobbborgogggrborbbvgbbvvgoovggvgbrgobbrbogbobbrvgrgvrovvvbbvvgvgboooggvrrvggogbogbgrooogoobvrbovgggbgvbvvgoovrggorgggvooggoovbgoobrbovrgobgbbrvgovrgbogobgobrrvvgvrvrboroobbrvvgrovobbgoogbrrggbggbgrbrbobggvovbgggovvgvoooggvobvgbvgrgbgbgboogobogggrobgovgovgvorogggrrbroggogrgrobrggovoggorrrbrgrgggbovvgvbroggrvgogoboogoogbvbobobbgborgggvbgoogbvgbgobvroovogobovgbvrbbbbrbgogggbbvvrgbrooovbvbbrggrobvgorogvgrgobogbrvggrrbrvbggbvoggvgrrrobb"
