package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
	"unicode"

	_ "github.com/mattn/go-sqlite3"
)

type ObjectStack struct {
	stack []string
}

func NewObjectStack() *ObjectStack {
	return &ObjectStack{stack: make([]string, 0)}
}

func (s *ObjectStack) AddObject(object string) {
	s.stack = append(s.stack, object)
}

func (s *ObjectStack) Top() string {
	if len(s.stack) == 0 {
		return ""
	}
	return s.stack[len(s.stack)-1]
}

func (s *ObjectStack) Len() int {
	return len(s.stack)
}

func (s *ObjectStack) String() string {
	return fmt.Sprint(s.stack)
}

func (s *ObjectStack) PossibleNextObjects(changeCondition string, availableObjects []string) []string {
	shapes := "sScCtT"
	colors := "123"

	possibleShapes := ""
	possibleColors := ""

	if changeCondition == "*" {
		fmt.Println("First tile. All choices are possible.")
		possibleShapes = shapes
		possibleColors = colors
	} else {
		top := s.Top()
		if top == "" {
			return nil
		}

		if changeCondition == "f" {
			switch top[0] {
			case 's':
				possibleShapes = "ct"
			case 'S':
				possibleShapes = "CT"
			case 'c':
				possibleShapes = "st"
			case 'C':
				possibleShapes = "ST"
			case 't':
				possibleShapes = "sc"
			case 'T':
				possibleShapes = "SC"
			}
			possibleColors = string(top[2])
		}

		if changeCondition == "s" {
			switch top[0] {
			case 's':
				possibleShapes = "S"
			case 'S':
				possibleShapes = "s"
			case 'c':
				possibleShapes = "C"
			case 'C':
				possibleShapes = "c"
			case 't':
				possibleShapes = "T"
			case 'T':
				possibleShapes = "t"
			}
			possibleColors = string(top[2])
		}

		if changeCondition == "c" {
			possibleColors = ""
			for _, color := range colors {
				if string(color) != string(top[2]) {
					possibleColors += string(color)
				}
			}
			possibleShapes = string(top[0])
		}
	}

	var combinations []string
	for _, shape := range possibleShapes {
		for _, color := range possibleColors {
			combinations = append(combinations, fmt.Sprintf("%c %c", shape, color))
		}
	}

	return filterAvailable(combinations, availableObjects)
}

func (s *ObjectStack) IsPossibleNextObject(changeCondition string, availableObjects []string, candidate string) bool {
	for _, object := range s.PossibleNextObjects(changeCondition, availableObjects) {
		if object == candidate {
			return true
		}
	}
	return false
}

func filterAvailable(candidates, available []string) []string {
	var filtered []string
	for _, candidate := range candidates {
		for _, item := range available {
			if candidate == item {
				filtered = append(filtered, candidate)
				break
			}
		}
	}
	return filtered
}

func contains(slice []string, value string) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}

type ObjectDecoder struct{}

func (d *ObjectDecoder) IsValid(object string) bool {
	if len(object) < 3 {
		return false
	}
	return unicode.IsLetter(rune(object[0])) && unicode.IsDigit(rune(object[2]))
}

func (d *ObjectDecoder) Decode(object string) string {
	if !d.IsValid(object) {
		return "Unknown tile"
	}

	size := ""
	shape := ""
	color := ""

	if unicode.IsLower(rune(object[0])) {
		size = "A small"
	} else {
		size = "A large"
	}

	switch strings.ToLower(string(object[0])) {
	case "s":
		shape = "square"
	case "c":
		shape = "circle"
	case "t":
		shape = "triangle"
	}

	switch object[2] {
	case '1':
		color = "red"
	case '2':
		color = "green"
	case '3':
		color = "blue"
	}

	return fmt.Sprintf("%s %s %s", size, color, shape)
}

type ObjectStackGame struct{}

func (g *ObjectStackGame) Play() {
	db, err := sql.Open("sqlite3", "ObjectStack.db")
	if err != nil {
		fmt.Println("Database error. Shutting down.")
		return
	}
	defer db.Close()

	createTable := `CREATE TABLE IF NOT EXISTS statistics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		begin_time REAL,
		end_time REAL,
		duration_rounded REAL,
		objects_in_stack INTEGER,
		unused_objects INTEGER,
		score INTEGER,
		win TEXT,
		stack TEXT,
		unused TEXT,
		player_name TEXT
	);`
	if _, err := db.Exec(createTable); err != nil {
		fmt.Println("Database error. Shutting down.")
		return
	}

	highscore := 0
	hsPlayerName := "Nobody"
	row := db.QueryRow("SELECT MAX(score), player_name FROM statistics;")
	var scoreValue sql.NullInt64
	var nameValue sql.NullString
	if err := row.Scan(&scoreValue, &nameValue); err == nil {
		if scoreValue.Valid {
			highscore = int(scoreValue.Int64)
		}
		if nameValue.Valid {
			hsPlayerName = nameValue.String
		}
	}

	beginTime := time.Now()
	endTime := beginTime

	available := []string{
		"s 1", "S 1", "s 2", "S 2", "s 3", "S 3",
		"c 1", "C 1", "c 2", "C 2", "c 3", "C 3",
		"t 1", "T 1", "t 2", "T 2", "t 3", "T 3",
	}

	stack := NewObjectStack()
	decoder := &ObjectDecoder{}
	condition := "*"
	win := false

	fmt.Println("****************")
	fmt.Println("* OBJECT STACK *")
	fmt.Println("****************")
	fmt.Printf("Highscore: %s/%d.\n", hsPlayerName, highscore)

	reader := bufio.NewReader(os.Stdin)

	for len(available) > 0 && len(stack.PossibleNextObjects(condition, available)) > 0 && !win {
		fmt.Println("Available tiles:")
		fmt.Println(available)

		nextObject := readLine(reader, "Choose the tile to be added on the stack: ")
		nextObject = strings.TrimSpace(nextObject)

		if decoder.IsValid(nextObject) {
			fmt.Printf("You chose the tile: %s. %s.\n", nextObject, decoder.Decode(nextObject))
		} else {
			fmt.Println("Your input is not a valid tile!")
		}

		if stack.IsPossibleNextObject(condition, available, nextObject) {
			stack.AddObject(nextObject)
			available = removeObject(available, nextObject)
			fmt.Printf("Current stack: %s\n", stack.String())
			fmt.Printf("Topmost tile: %s. %s.\n", stack.Top(), decoder.Decode(stack.Top()))
			fmt.Println("Available tiles:")
			fmt.Println(available)

			if len(available) <= 0 {
				win = true
			} else {
				condition = ""
				for condition != "f" && condition != "s" && condition != "c" {
					condition = strings.TrimSpace(readLine(reader, "Choose the change condition for the next tile (f/s/c): "))
				}
				fmt.Printf("You chose the condition: %s\n", condition)
				fmt.Println("Possibilities for the next tile to be stacked:")
				possibleShapes := stack.PossibleNextObjects(condition, available)
				fmt.Println(possibleShapes)
			}
		} else {
			fmt.Println("The tile you chose is not available.")
		}
	}

	endTime = time.Now()
	duration := endTime.Sub(beginTime).Seconds()
	durationRounded := math.Round(duration*100) / 100
	objectsInStack := stack.Len()
	unusedObjects := len(available)

	score := int(math.Round((1.0 / durationRounded) * math.Pow(float64(objectsInStack), 4) * 200))
	if durationRounded < 4.0 {
		score = 0
	}

	if win {
		fmt.Println("Congratulations! You stacked all the tiles!")
	} else {
		fmt.Println("You lost. You could not stack all the tiles.")
	}
	fmt.Printf("You stacked %d tiles and left unstacked %d tiles.\n", objectsInStack, unusedObjects)
	fmt.Printf("The duration of the game was %.2f seconds.\n", durationRounded)
	fmt.Printf("You got %d points.\n", score)
	if score > highscore {
		fmt.Printf("You got a new highscore! Previous highscore: %s/%d.\n", hsPlayerName, highscore)
	}
	if durationRounded < 4.0 {
		fmt.Println("No points are given for a game under 4 seconds.")
	}

	playerName := readLine(reader, "Please input your name: ")
	playerName = strings.TrimSpace(playerName)

	insertQuery := `INSERT INTO statistics (begin_time, end_time, duration_rounded, objects_in_stack, unused_objects, score, win, stack, unused, player_name)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`
	_, err = db.Exec(insertQuery,
		beginTime.Unix(),
		endTime.Unix(),
		durationRounded,
		objectsInStack,
		unusedObjects,
		score,
		fmt.Sprintf("%t", win),
		stack.String(),
		fmt.Sprint(available),
		playerName,
	)
	if err != nil {
		fmt.Println("Failed to save statistics.")
	}
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil {
		return strings.TrimSpace(line)
	}
	return strings.TrimSpace(line)
}

func removeObject(objects []string, target string) []string {
	result := make([]string, 0, len(objects))
	for _, object := range objects {
		if object != target {
			result = append(result, object)
		}
	}
	return result
}

func main() {
	game := &ObjectStackGame{}
	game.Play()
}
