package main
import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"sync"
	"sort"
)

type AnswerStruct struct {
	Words string
	Count int
}

type Freq struct {
	mu sync.Mutex
	words map[string]int
}

func (f *Freq) Merge(part map[string]int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for k, v := range part {
		f.words[k] += v
	}
}

func countWords(filename string) (map[string]int, error) {
	result_map := map[string]int{}
	file, err := os.OpenFile(filename, os.O_RDONLY, 0666)
	if err != nil {
		fmt.Printf("It is impossible to open the file %s", filename)
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		str := scanner.Text()
		for _, v := range strings.Fields(strings.ToLower(str)){
			v = strings.Trim(v, "\".,!?;:\"()\"")
			if v == "" {
				continue
			}
			result_map[v]++
		}
	}
	return result_map, nil
}

func analizFile(filename string, wg *sync.WaitGroup, answer *Freq) {
	defer wg.Done()
	date_from_file, err := countWords(filename)
	if err != nil {
		fmt.Printf("The file %s cannot be processed", filename)
		return
	}
	answer.Merge(date_from_file)
}

func main() {
	var wg sync.WaitGroup
	var answer Freq = Freq{words: make(map[string]int)}
	wg.Add(1)
	go analizFile("tekst1", &wg, &answer)
	wg.Add(1)
	go analizFile("tekst2", &wg, &answer)
	wg.Add(1)
	go analizFile("tekst3", &wg, &answer)

	wg.Wait()
	
	result := make([]AnswerStruct, 0, len(answer.words))
	for k, v := range answer.words {
		new_element := AnswerStruct{k, v}
		result = append(result, new_element)
	}

	sort.Slice(result, func(i, j int) bool {
		return (result[i].Count > result[j].Count)
	})
	fmt.Println(result[:5])
}	