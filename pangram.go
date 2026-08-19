package main

import (
	"bufio"
	"fmt"
	"os"
	"simd/archsimd"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Profile struct {
	vector archsimd.Uint8x16
}

func ProfileFromArray(array [16]uint8) Profile {
	return Profile{archsimd.LoadUint8x16Array(&array)}
}

func (p Profile) ToArray() [16]uint8 {
	var array [16]uint8
	p.vector.StoreArray(&array)
	return array
}

func ProfileFromConstants(constants *[26]int) Profile {
	var array [16]uint8

	array[0] = uint8(constants[4])
	array[1] = uint8(constants[5])
	array[2] = uint8(constants[6])
	array[3] = uint8(constants[7])
	array[4] = uint8(constants[8])
	array[5] = uint8(constants[11])
	array[6] = uint8(constants[13])
	array[7] = uint8(constants[14])
	array[8] = uint8(constants[17])
	array[9] = uint8(constants[18])
	array[10] = uint8(constants[19])
	array[11] = uint8(constants[20])
	array[12] = uint8(constants[21])
	array[13] = uint8(constants[22])
	array[14] = uint8(constants[23])
	array[15] = uint8(constants[24])

	return ProfileFromArray(array)
}

func (p Profile) With(initialConstants *[26]int) [26]int {
	return [26]int{
		initialConstants[0],
		initialConstants[1],
		initialConstants[2],
		initialConstants[3],
		int(p.Get('e')),
		int(p.Get('f')),
		int(p.Get('g')),
		int(p.Get('h')),
		int(p.Get('i')),
		initialConstants[9],
		initialConstants[10],
		int(p.Get('l')),
		initialConstants[12],
		int(p.Get('n')),
		int(p.Get('o')),
		initialConstants[15],
		initialConstants[16],
		int(p.Get('r')),
		int(p.Get('s')),
		int(p.Get('t')),
		int(p.Get('u')),
		int(p.Get('v')),
		int(p.Get('w')),
		int(p.Get('x')),
		int(p.Get('y')),
		initialConstants[25],
	}
}

func (a Profile) Add(b Profile) Profile {
	return Profile{a.vector.Add(b.vector)}
}

func (p Profile) AddTo(constants *[26]int) [26]int {
	sum := *constants

	sum[4] += int(p.Get('e'))
	sum[5] += int(p.Get('f'))
	sum[6] += int(p.Get('g'))
	sum[7] += int(p.Get('h'))
	sum[8] += int(p.Get('i'))
	sum[11] += int(p.Get('l'))
	sum[13] += int(p.Get('n'))
	sum[14] += int(p.Get('o'))
	sum[17] += int(p.Get('r'))
	sum[18] += int(p.Get('s'))
	sum[19] += int(p.Get('t'))
	sum[20] += int(p.Get('u'))
	sum[21] += int(p.Get('v'))
	sum[22] += int(p.Get('w'))
	sum[23] += int(p.Get('x'))
	sum[24] += int(p.Get('y'))

	return sum
}

func letterPos(letter byte) uint8 {
	switch letter {
	case 'e':
		return 0
	case 'f':
		return 1
	case 'g':
		return 2
	case 'h':
		return 3
	case 'i':
		return 4
	case 'l':
		return 5
	case 'n':
		return 6
	case 'o':
		return 7
	case 'r':
		return 8
	case 's':
		return 9
	case 't':
		return 10
	case 'u':
		return 11
	case 'v':
		return 12
	case 'w':
		return 13
	case 'x':
		return 14
	case 'y':
		return 15

	default:
		panic("unsupported letter")
	}
}

func (p Profile) Get(letter byte) uint8 {
	return p.vector.GetElem(letterPos(letter))
}

func (p Profile) Set(letter byte, value uint8) Profile {
	return Profile{p.vector.SetElem(letterPos(letter), value)}
}

var NUMBER_WORDS = [...]string{
	"", "one", "two", "three", "four", "five", "six", "seven", "eight",
	"nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen",
	"sixteen", "seventeen", "eighteen", "nineteen", "twenty", "twenty-one",
	"twenty-two", "twenty-three", "twenty-four", "twenty-five", "twenty-six",
	"twenty-seven", "twenty-eight", "twenty-nine", "thirty", "thirty-one",
	"thirty-two", "thirty-three", "thirty-four", "thirty-five", "thirty-six",
	"thirty-seven", "thirty-eight", "thirty-nine", "forty", "forty-one",
	"forty-two", "forty-three", "forty-four", "forty-five", "forty-six",
	"forty-seven", "forty-eight", "forty-nine", "fifty",
}

func NumberProfiles() [51]Profile {
	var profiles [51]Profile

	for i, numberWord := range NUMBER_WORDS {
		profile := Profile{}

		for j := 0; j < len(numberWord); j++ {
			letter := numberWord[j]
			if letter >= 'a' && letter <= 'z' {
				profile = profile.Set(letter, profile.Get(letter)+1)
			}
		}

		if i != 1 {
			profile = profile.Set('s', profile.Get('s')+1) // Add the plural 's' except for 'one'.
		}

		profiles[i] = profile
	}

	return profiles
}

var LETTERS_NOT_IN_NUMBER_WORDS = [...]byte{'a', 'b', 'c', 'd', 'j', 'k', 'm', 'p', 'q', 'z'}

func InitialTextConstants(s string, numberProfiles *[51]Profile) [26]int {
	constants := [26]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1} // Add one of each letter.

	lowercase := strings.ToLower(s)
	for i := 0; i < len(lowercase); i++ {
		letter := lowercase[i]
		if letter >= 'a' && letter <= 'z' {
			constants[letter-'a']++ // Add the letters from the string.
		}
	}

	for _, letter := range LETTERS_NOT_IN_NUMBER_WORDS {
		count := constants[letter-'a']
		constants = numberProfiles[count].AddTo(&constants)
	}

	return constants
}

func DecodeSolution(initialText string, solution *[26]int) string {
	prefix, finalDelimiter := initialText, ", "
	if p, ok := strings.CutSuffix(initialText, " and"); ok {
		prefix, finalDelimiter = p, " and "
	} else if p, ok := strings.CutSuffix(initialText, " &"); ok {
		prefix, finalDelimiter = p, " & "
	}

	var sb strings.Builder
	sb.WriteString(prefix)
	sb.WriteByte(' ')

	for i, count := range solution {
		numberWord := NUMBER_WORDS[count]

		letter := byte('a' + i)
		plural := ""
		if count > 1 {
			plural = "'s"
		}

		delimiter := ", "
		switch i {
		case 24:
			delimiter = finalDelimiter
		case 25:
			delimiter = ""
		}

		fmt.Fprintf(&sb, "%s %c%s%s", numberWord, letter, plural, delimiter)
	}

	sb.WriteByte('.')
	return sb.String()
}

func PangramMachine(initialConstants *[26]int, profiles *[51]Profile, onSolution func([26]int)) uint64 {
	sumprofile := ProfileFromConstants(initialConstants)

	var total uint64
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Iterate through every combination within the specified ranges.
	for eCounter := 25; eCounter <= 32; eCounter++ {
		wg.Add(1)
		go func(eCounter int) {
			defer wg.Done()
			sumprofile := sumprofile.Add(profiles[eCounter])
			var numIterations uint64

			for fCounter := 4; fCounter <= 9; fCounter++ {
				sumprofile := sumprofile.Add(profiles[fCounter])
				for hCounter := 3; hCounter <= 8; hCounter++ {
					sumprofile := sumprofile.Add(profiles[hCounter])
					for iCounter := 8; iCounter <= 14; iCounter++ {
						sumprofile := sumprofile.Add(profiles[iCounter])
						for nCounter := 17; nCounter <= 23; nCounter++ {
							sumprofile := sumprofile.Add(profiles[nCounter])
							for oCounter := 12; oCounter <= 17; oCounter++ {
								sumprofile := sumprofile.Add(profiles[oCounter])
								for rCounter := 3; rCounter <= 8; rCounter++ {
									sumprofile := sumprofile.Add(profiles[rCounter])
									for sCounter := 24; sCounter <= 30; sCounter++ {
										sumprofile := sumprofile.Add(profiles[sCounter])
										for tCounter := 18; tCounter <= 24; tCounter++ {
											sumprofile := sumprofile.Add(profiles[tCounter])
											for uCounter := 1; uCounter <= 6; uCounter++ {
												sumprofile := sumprofile.Add(profiles[uCounter])
												for vCounter := 3; vCounter <= 8; vCounter++ {
													sumprofile := sumprofile.Add(profiles[vCounter])
													for wCounter := 7; wCounter <= 13; wCounter++ {
														sumprofile := sumprofile.Add(profiles[wCounter])
														numIterations++

														// Detect the values for g, l, x, y based on the window-detectors optimisation.
														detectedG := sumprofile.Get('g')
														if detectedG < 2 || detectedG > 7 || detectedG == 6 {
															continue
														}

														detectedL := sumprofile.Get('l')
														if detectedL > 4 {
															continue
														}

														detectedX := sumprofile.Get('x')
														if detectedX > 5 {
															continue
														}

														detectedY := sumprofile.Get('y')
														if detectedY < 3 || detectedY > 5 {
															continue
														}

														// Calculate the final sumprofile.
														sumprofile = sumprofile.Add(profiles[detectedG])
														sumprofile = sumprofile.Add(profiles[detectedL])
														sumprofile = sumprofile.Add(profiles[detectedX])
														sumprofile = sumprofile.Add(profiles[detectedY])

														// Check if the claimed numbers balance with the true numbers.
														array := sumprofile.ToArray()
														e, f, h, i, n, o, r, s, t, u, v, w := array[0], array[1], array[3], array[4], array[6], array[7], array[8], array[9], array[10], array[11], array[12], array[13]

														if int(e) != eCounter {
															continue
														}
														if int(f) != fCounter {
															continue
														}
														if int(h) != hCounter {
															continue
														}
														if int(i) != iCounter {
															continue
														}
														if int(n) != nCounter {
															continue
														}
														if int(o) != oCounter {
															continue
														}
														if int(r) != rCounter {
															continue
														}
														if int(s) != sCounter {
															continue
														}
														if int(t) != tCounter {
															continue
														}
														if int(u) != uCounter {
															continue
														}
														if int(v) != vCounter {
															continue
														}
														if int(w) != wCounter {
															continue
														}

														mu.Lock()
														onSolution(sumprofile.With(initialConstants))
														mu.Unlock()
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}

			atomic.AddUint64(&total, numIterations)
		}(eCounter)
	}

	wg.Wait()
	return total
}

func main() {
	fmt.Print("Enter initial text: ")
	reader := bufio.NewReader(os.Stdin)
	initialText, err := reader.ReadString('\n')
	if err != nil {
		panic(err)
	}
	if stat, err := os.Stdin.Stat(); err == nil && stat.Mode()&os.ModeCharDevice == 0 {
		fmt.Print(initialText)
	}

	profiles := NumberProfiles()
	constants := InitialTextConstants(initialText, &profiles)
	fmt.Printf("Initial constants: %v\n", constants)
	fmt.Println("\nRunning Pangram Machine Mark II...")

	start := time.Now()
	numIterations := PangramMachine(&constants, &profiles, func(solution [26]int) {
		fmt.Println("EUREKA!", solution)
		fmt.Printf("%s\n\n", DecodeSolution(initialText, &solution))
	})

	elapsed := time.Since(start).Seconds()
	megahertz := float64(numIterations) / elapsed / 1_000_000.0
	fmt.Printf("Finished %d iterations in %.2f seconds which is equivalent to %.1f MHz.\n", numIterations, elapsed, megahertz)
}
