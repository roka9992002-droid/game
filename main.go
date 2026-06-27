package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

type Choice int

const (
	Scissors Choice = iota
	Rock
	Paper
)

var choiceNames = map[Choice]string{
	Scissors: "가위",
	Rock:     "바위",
	Paper:    "보",
}

func computerChoice() Choice {
	return Choice(rand.Intn(3))
}

// 1: 플레이어 승, -1: 컴퓨터 승, 0: 무승부
func judge(player, computer Choice) int {
	if player == computer {
		return 0
	}
	if (player == Scissors && computer == Paper) ||
		(player == Rock && computer == Scissors) ||
		(player == Paper && computer == Rock) {
		return 1
	}
	return -1
}

func parseInput(input string) (Choice, bool) {
	switch strings.TrimSpace(input) {
	case "1", "가위":
		return Scissors, true
	case "2", "바위":
		return Rock, true
	case "3", "보":
		return Paper, true
	}
	return 0, false
}

func main() {
	rand.Seed(time.Now().UnixNano())
	scanner := bufio.NewScanner(os.Stdin)

	wins, losses, draws := 0, 0, 0

	fmt.Println("=== 가위바위보 게임 ===")
	fmt.Println("종료하려면 'q'를 입력하세요.\n")

	for {
		fmt.Println("선택하세요: 1(가위)  2(바위)  3(보)")
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())

		if input == "q" || input == "Q" {
			break
		}

		player, ok := parseInput(input)
		if !ok {
			fmt.Println("잘못된 입력입니다. 1, 2, 3 또는 가위/바위/보를 입력하세요.\n")
			continue
		}

		computer := computerChoice()
		result := judge(player, computer)

		fmt.Printf("나: %s  |  컴퓨터: %s  →  ", choiceNames[player], choiceNames[computer])
		switch result {
		case 1:
			fmt.Println("승리!")
			wins++
		case -1:
			fmt.Println("패배...")
			losses++
		case 0:
			fmt.Println("무승부")
			draws++
		}
		fmt.Printf("전적: %d승 %d패 %d무\n\n", wins, losses, draws)
	}

	total := wins + losses + draws
	fmt.Printf("\n=== 게임 종료 ===\n")
	fmt.Printf("총 %d판: %d승 %d패 %d무\n", total, wins, losses, draws)
	if total > 0 {
		fmt.Printf("승률: %.1f%%\n", float64(wins)/float64(total)*100)
	}
}
