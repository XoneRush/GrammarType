package main

import (
	"fmt"
	"log"
	"regexp"
	"strings"
)

type Error struct {
	message string
}

func (err *Error) Error() string {
	return err.message
}

var IsntRuleErr = Error{
	message: "It isnt a rule!",
}

// Входные данные, правила
// var grammarRules = []string{"S->aAa", "A->bcb|bcbA"}

// type3
var grammarRules = []string{"S->Aa|Ba", "A->a|Ba", "B->b|Bb|Ab"}

//type 2
//var grammarRules = []string{"S->aAa", "A->bcb|bcbA"}

//type 1
//var grammarRules = []string{"S->aSBC|abc", "CB->BC", "BB->bb", "bC->bc", "cC->cc"}

func main() {
	fmt.Println("Грамматика является типом", Analyze(), "по классификации Хомского")
}

func Analyze() int {
	if IsTypeThree() {
		return 3
	} else if IsTypeTwo() {
		return 2
	} else if IsTypeOne() {
		return 1
	}
	return 0
}

func IsTypeThree() bool {
	for _, rule := range grammarRules {
		left, right, err := divideToParts(rule)
		if err != nil {
			log.Fatalf(err.Error())
		}

		matched, _ := regexp.MatchString("^[A-Z]$", left)
		if !matched {
			return false
		}
		//Проверка на нулевую
		if strings.Contains(right, "~") {
			return false
		}

		if !checkSubrules("^[a-z0-9][A-Z]$|^[A-Z][a-z0-9]$|^[a-z0-9]$", right) {
			return false
		}
	}
	return true
}

func IsTypeTwo() bool {
	for _, rule := range grammarRules {
		left, right, err := divideToParts(rule)
		if err != nil {
			log.Fatalf(err.Error())
		}

		matched, _ := regexp.MatchString("^[A-Z]$", left)
		if !matched {
			return false
		}

		if !checkSubrules("^[a-zA-Z0-9~]+$", right) {
			return false
		}
	}
	return true
}

func IsTypeOne() bool {
	for _, rule := range grammarRules {
		left, right, err := divideToParts(rule)
		if err != nil {
			log.Fatalf(err.Error())
		}

		if len(left) > len(right) || len(left) > 3 {
			return false
		}

		matched, _ := regexp.MatchString("^[a-zA-Z0-9]+$", left)
		if !matched {
			return false
		}

		if !checkSubrules("^[a-zA-Z0-9]+$", right) {
			return false
		}
	}
	return true
}

func divideToParts(rule string) (string, string, error) {
	parts := strings.Split(rule, "->")
	if len(parts) != 2 {
		return "", "", &IsntRuleErr
	}

	left := parts[0]
	right := parts[1]

	return left, right, nil
}

func checkSubrules(regular string, toCheck string) bool {
	subRules := strings.Split(toCheck, "|")
	for _, sub_rule := range subRules {
		matched, _ := regexp.MatchString(regular, sub_rule)
		if !matched {
			return false
		}
	}
	return true
}
