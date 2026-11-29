func groupAnagrams(strs []string) [][]string {
	mapOfStrs := make(map[[26]int][]string)
	for _, val := range strs {
		freq := [26]int{}
		for _, ch := range val {
			freq[ch-'a'] += 1
		}
		mapOfStrs[freq] = append(mapOfStrs[freq], val)
	}
	res := make([][]string, 0, len(mapOfStrs))
	for _, group := range mapOfStrs {
		res = append(res, group)
	}
	return res
}
