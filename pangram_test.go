package main

import (
	"sort"
	"testing"
)

func TestDecodeSolutionFirstEverSelfEnumeratingPangram(t *testing.T) {
	initialText := "This pangram lists and"
	solution := [26]int{4, 1, 1, 2, 29, 8, 3, 5, 11, 1, 1, 3, 2, 22, 15, 2, 1, 7, 26, 19, 4, 5, 9, 2, 4, 1} // page 18

	decoded := DecodeSolution(initialText, &solution)
	want := "This pangram lists four a's, one b, one c, two d's, twenty-nine e's, eight f's, three g's, five h's, eleven i's, one j, one k, three l's, two m's, twenty-two n's, fifteen o's, two p's, one q, seven r's, twenty-six s's, nineteen t's, four u's, five v's, nine w's, two x's, four y's and one z."

	if decoded != want {
		t.Errorf("DecodeSolution() = %q, want %q", decoded, want)
	}
}

func TestInitialTextConstantsFromString(t *testing.T) {
	profiles := NumberProfiles()
	constants := InitialTextConstants("This pangram contains and", &profiles)

	//  a  b  c  d  e  f  g  h  i  j  k  l  m  n   o   p  q  r  s  t  u  v  w  x  y  z
	want := [26]int{
		5, 1, 2, 2, 7, 2, 2, 2, 4, 1, 1, 1, 2, 10, 11, 2, 1, 2, 8, 7, 1, 2, 5, 1, 1, 1,
	}

	if constants != want {
		t.Errorf("InitialTextConstants() = %v, want %v", constants, want)
	}
}

func TestNumberProfilesContainLetterTalliesIncludingPluralS(t *testing.T) {
	profiles := NumberProfiles()

	//  e  f  g  h  i  l  n  o  r  s  t  u  v  w  x  y
	assertProfileArray(t, profiles[1].ToArray(), [16]uint8{
		1, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0,
	}) // one (no plural)
	assertProfileArray(t, profiles[2].ToArray(), [16]uint8{
		0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 1, 0, 0, 1, 0, 0,
	}) // two
	assertProfileArray(t, profiles[3].ToArray(), [16]uint8{
		2, 0, 0, 1, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0, 0, 0,
	}) // three
	assertProfileArray(t, profiles[15].ToArray(), [16]uint8{
		2, 2, 0, 0, 1, 0, 1, 0, 0, 1, 1, 0, 0, 0, 0, 0,
	}) // fifteen
	assertProfileArray(t, profiles[23].ToArray(), [16]uint8{
		3, 0, 0, 1, 0, 0, 1, 0, 1, 1, 3, 0, 0, 1, 0, 1,
	}) // twenty-three
}

func assertProfileArray(t *testing.T, got, want [16]uint8) {
	t.Helper()
	if got != want {
		t.Errorf("profile array = %v, want %v", got, want)
	}
}

func TestPangramMachineFindsFirstEverSelfEnumeratingPangram(t *testing.T) {
	profiles := NumberProfiles()
	initialConstants := InitialTextConstants("This pangram lists and", &profiles)

	var solutions [][26]int
	PangramMachine(&initialConstants, &profiles, func(solution [26]int) {
		solutions = append(solutions, solution)
	})

	//  a  b  c  d  e   f  g  h  i   j  k  l  m  n   o   p  q  r  s   t   u  v  w  x  y  z
	want := [26]int{
		4, 1, 1, 2, 29, 8, 3, 5, 11, 1, 1, 3, 2, 22, 15, 2, 1, 7, 26, 19, 4, 5, 9, 2, 4, 1,
	} // page 18
	if len(solutions) != 1 || solutions[0] != want {
		t.Errorf("got %v, want %v (len %d)", solutions, []interface{}{want}, len(solutions))
	}
}

func TestPangramMachineFindsSecondEverSelfEnumeratingPangram(t *testing.T) {
	profiles := NumberProfiles()
	initialConstants := InitialTextConstants("This pangram contains &", &profiles)

	var solutions [][26]int
	PangramMachine(&initialConstants, &profiles, func(solution [26]int) {
		solutions = append(solutions, solution)
	})

	//  a  b  c  d  e   f  g  h  i   j  k  l  m  n   o   p  q  r  s   t   u  v  w  x  y  z
	want := [26]int{
		4, 1, 2, 1, 30, 6, 5, 7, 11, 1, 1, 2, 2, 18, 15, 2, 1, 5, 27, 18, 2, 7, 8, 2, 3, 1,
	} // page 18
	if len(solutions) != 1 || solutions[0] != want {
		t.Errorf("got %v, want %v (len %d)", solutions, []interface{}{want}, len(solutions))
	}
}

func TestPangramMachineFindsFirstBimagicSelfEnumeratingPangram(t *testing.T) {
	profiles := NumberProfiles()
	initialConstants := InitialTextConstants("This autogram contains and", &profiles)

	var solutions [][26]int
	PangramMachine(&initialConstants, &profiles, func(solution [26]int) {
		solutions = append(solutions, solution)
	})
	sort.Slice(solutions, func(i, j int) bool {
		for k := 0; k < 26; k++ {
			if solutions[i][k] != solutions[j][k] {
				return solutions[i][k] < solutions[j][k]
			}
		}
		return false
	})

	//   a  b  c  d  e   f  g  h  i   j  k  l  m  n   o   p  q  r  s   t   u  v  w  x  y  z
	wants := [][26]int{
		{5, 1, 2, 2, 26, 6, 2, 4, 13, 1, 1, 1, 2, 21, 16, 1, 1, 5, 27, 20, 3, 6, 9, 5, 5, 1}, // page 23
		{5, 1, 2, 2, 31, 5, 5, 8, 12, 1, 1, 2, 2, 18, 16, 1, 1, 6, 27, 21, 3, 7, 8, 3, 4, 1}, // page 22
	}

	if len(solutions) != len(wants) {
		t.Fatalf("got %d solutions %v, want %d", len(solutions), solutions, len(wants))
	}
	for i, want := range wants {
		if solutions[i] != want {
			t.Errorf("solution[%d] = %v, want %v", i, solutions[i], want)
		}
	}
}
