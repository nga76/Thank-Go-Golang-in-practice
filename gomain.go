package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

func main() {
	phrase := readString()
	// 1. Разбейте фразу на слова, используя `strings.Fields()`
	// 2. Возьмите первую букву каждого слова и приведите
	//    ее к верхнему регистру через `unicode.ToUpper()`
	// 3. Если слово начинается не с буквы, игнорируйте его
	//    проверяйте через `unicode.IsLetter()`
	// 4. Составьте слово из получившихся букв и запишите его
	//    в переменную `abbr`
	// ...
	// будущая аббревиатура
	var abbr []rune
	for _, word := range words {
		// возьмите первую букву каждого слова
		letter := []rune(word)[0]

		// если слово начинается не с буквы, игнорируйте его
		if !unicode.IsLetter(letter) {
			continue
		}

		// приведите первую букву к верхнему регистру
		// cоставьте слово из получившихся букв
		abbr = append(abbr, unicode.ToUpper(letter))
	}

	fmt.Println(string(abbr))
}

// ┌─────────────────────────────────┐
// │ не меняйте код ниже этой строки │
// └─────────────────────────────────┘

// readString читает строку из `os.Stdin` и возвращает ее
func readString() string {
	rdr := bufio.NewReader(os.Stdin)
	str, _ := rdr.ReadString('\n')
	return str
}
