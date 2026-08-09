// package anagram

// import (
//     s "strings"
//     "slices"
// )

// func Detect(subject string, candidates []string) []string {
//     lsubject := s.ToLower(subject)
// 	res := []string{}
    
//     subrunes := []rune(lsubject)
//     slices.Sort(subrunes)
    
//     for _, c := range candidates {
//         lc := s.ToLower(c)

//         if lc == lsubject {
//             continue
//         }

//         ccrunes := []rune(c)
//         slices.Sort(ccrunes)

//         if slices.Equal(ccrunes, subrunes) {
//             res = append(res, c)
//         }
//     }

//     return res
// }
package anagram

import (
	"slices"
	s "strings"
)

func Detect(subject string, candidates []string) []string {
	lsubject := s.ToLower(subject)
	res := []string{}

	// Convert subject to runes and sort them
	subjectRunes := []rune(lsubject)
	slices.Sort(subjectRunes)

	for _, c := range candidates {
		lc := s.ToLower(c)

		// A word is not an anagram of itself (case-insensitive check)
		if lc == lsubject {
			continue
		}

		// Convert candidate to runes and sort them
		candidateRunes := []rune(lc)
		slices.Sort(candidateRunes)

		// If the sorted characters match perfectly, it's an anagram
		if slices.Equal(subjectRunes, candidateRunes) {
			res = append(res, c)
		}
	}

	return res
}
