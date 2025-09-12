package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// вам надо написать более быструю оптимальную этой функции

type User struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Browsers []string `json:"browsers"`
}

func FastSearch(out io.Writer) {
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	emailRegex := regexp.MustCompile("@")
	androidRegex := regexp.MustCompile("Android")
	msieRegex := regexp.MustCompile("MSIE")

	seenBrowsers := make(map[string]bool)
	uniqueBrowsers := 0

	var foundUsers strings.Builder

	fileContents := bufio.NewScanner(file)

	userIndex := 0

	for fileContents.Scan() {
		lines := fileContents.Text()
		if lines == "" {
			continue
		}

		var user User

		err := json.Unmarshal([]byte(lines), &user)

		if err != nil {
			// Пропускаем некорректные строки
			userIndex++
			continue
		}

		isAndroid := false
		isMSIE := false

		for _, browser := range user.Browsers {
			if androidRegex.MatchString(browser) {
				isAndroid = true

				if !seenBrowsers[browser] {
					seenBrowsers[browser] = true
					uniqueBrowsers++
				}
			}

			if msieRegex.MatchString(browser) {
				isMSIE = true
				if !seenBrowsers[browser] {
					seenBrowsers[browser] = true
					uniqueBrowsers++
				}
			}
		}

		if isAndroid && isMSIE {
			email := emailRegex.ReplaceAllString(user.Email, " [at] ")
			foundUsers.WriteString(fmt.Sprintf("[%d] %s <%s>\n", userIndex, user.Name, email))
		}

		userIndex++

		if err := fileContents.Err(); err != nil {
			panic(err)
		}

		fmt.Fprintln(out, "found users:\n"+foundUsers.String())
		fmt.Fprintln(out, "Total unique browsers", len(seenBrowsers))

		/* browser, ok := browserRaw.(string)
					if !ok {
						// log.Println("cant cast browser to string")
						continue
					}
					if ok, err := regexp.MatchString("Android", browser); ok && err == nil {
						isAndroid = true
						notSeenBefore := true
						for _, item := range seenBrowsers {
							if item == browser {
								notSeenBefore = false
							}
						}
						if notSeenBefore {
							// log.Printf("SLOW New browser: %s, first seen: %s", browser, user["name"])
							seenBrowsers = append(seenBrowsers, browser)
							uniqueBrowsers++
						}
					}
				}

				for _, browserRaw := range browsers {
					browser, ok := browserRaw.(string)
					if !ok {
						// log.Println("cant cast browser to string")
						continue
					}
					if ok, err := regexp.MatchString("MSIE", browser); ok && err == nil {
						isMSIE = true
						notSeenBefore := true
						for _, item := range seenBrowsers {
							if item == browser {
								notSeenBefore = false
							}
						}
						if notSeenBefore {
							// log.Printf("SLOW New browser: %s, first seen: %s", browser, user["name"])
							seenBrowsers = append(seenBrowsers, browser)
							uniqueBrowsers++
						}
					}
				}

				if !(isAndroid && isMSIE) {
					continue
				}

				// log.Println("Android and MSIE user:", user["name"], user["email"])
				email := r.ReplaceAllString(user["email"].(string), " [at] ")
				foundUsers += fmt.Sprintf("[%d] %s <%s>\n", i, user["name"], email)
			}

			fmt.Fprintln(out, "found users:\n"+foundUsers)
			fmt.Fprintln(out, "Total unique browsers", len(seenBrowsers))
		}

		*/

		/*
			!!! !!! !!!
			обратите внимание - в задании обязательно нужен отчет
			делать его лучше в самом начале, когда вы видите уже узкие места, но еще не оптимизировалм их
			так же обратите внимание на команду в параметром -http
			перечитайте еще раз задание
			!!! !!! !!!
		*/
		SlowSearch(out)
	}
}
