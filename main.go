package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Vacancy struct {
	Company string `json:"company"`
	Grade   string `json:"grade"`
	Salary  int    `json:"salary"`
}

func (v Vacancy) String() string {
	return fmt.Sprintf("company = %s, grade = %s, salary = %d", v.Company, v.Grade, v.Salary)
}

var ErrInvalidArgument = errors.New("invalid argument")

func loadVacancies(filename string) ([]Vacancy, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return []Vacancy{}, nil
		}
		return nil, fmt.Errorf("loadVacancies: error read data file: %w", err)
	}

	var vacancies []Vacancy
	if err := json.Unmarshal(data, &vacancies); err != nil {
		return nil, fmt.Errorf("loadVacancies: error deserialize data: %w", err)
	}

	return vacancies, nil
}

func saveVacancies(filename string, vacancies []Vacancy) error {
	data, err := json.MarshalIndent(vacancies, "", "	")
	if err != nil {
		return fmt.Errorf("saveVacancies: error serialize data: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("saveVacancies: error write data file: %w", err)
	}

	return nil
}

func AddVacancy(vacancies []Vacancy, parts []string) ([]Vacancy, error) { // add <компания> <грейд> <зп>
	if len(parts) != 4 {
		return nil, fmt.Errorf("AddVacancy: %w: length parts must be 4", ErrInvalidArgument)
	}

	salary, err := strconv.Atoi(parts[3])
	if err != nil {
		return nil, fmt.Errorf("AddVacancy: %w: error convert salary", err)
	}

	if salary < 0 {
		return nil, fmt.Errorf("AddVacancy: %w: salary must be number greater 0", ErrInvalidArgument)
	}

	var newVacancy Vacancy
	newVacancy.Company = parts[1]
	newVacancy.Grade = parts[2]
	newVacancy.Salary = salary
	vacancies = append(vacancies, newVacancy)

	return vacancies, nil
}

func ListVacancies(vacancies []Vacancy) { // list
	if len(vacancies) == 0 {
		fmt.Println("Vacancies list is empty")
		return
	}
	fmt.Println("Vacancies:")
	for i, vacancy := range vacancies {
		fmt.Printf("%d) %v\n", i+1, vacancy)
	}
}

func TopVacancies(vacancies []Vacancy, parts []string) ([]Vacancy, error) { // top <N>
	if len(parts) != 2 {
		return nil, fmt.Errorf("TopVacancies: %w: length parts must be 2", ErrInvalidArgument)
	}

	topN, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("TopVacancies: %w: error convert number of top vacancies by salary", err)
	}

	if len(vacancies) == 0 {
		fmt.Println("Vacancies list is empty")
		return nil, nil
	} else if topN > len(vacancies) {
		return nil, fmt.Errorf("TopVacancies: %w: number of top vacancies by salary must not be greater than vacancies count", ErrInvalidArgument)
	} else if topN < 1 {
		return nil, fmt.Errorf("TopVacancies: %w: number of top vacancies by salary must be number greater 0", ErrInvalidArgument)
	}

	cmp := func(a, b Vacancy) int {
		if a.Salary == b.Salary {
			return 0
		} else if a.Salary > b.Salary {
			return -1
		} else {
			return 1
		}
	}

	res := make([]Vacancy, len(vacancies))
	copy(res, vacancies)
	slices.SortFunc(res, cmp)

	return res[:topN], nil
}

const dataFilename = "data.json"

func main() {
	vacancies, err := loadVacancies(dataFilename)
	if err != nil {
		fmt.Println("Error load data from file:", err)
		return
	}

	var exit bool
	scanner := bufio.NewScanner(os.Stdin)
	for !exit && scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		switch parts[0] {
		case "add": // add <компания> <грейд> <зп>
			res, err := AddVacancy(vacancies, parts)
			if err != nil {
				fmt.Println("add error:", err)
				continue
			}
			vacancies = res
		case "list": // list
			ListVacancies(vacancies)
		case "top": // top <N>
			top, err := TopVacancies(vacancies, parts)
			if err != nil {
				fmt.Println("top error:", err)
				continue
			}
			ListVacancies(top)
		case "exit":
			if err := saveVacancies(dataFilename, vacancies); err != nil {
				fmt.Println("Error save data to file:", err)
			}
			exit = true
		default:
			fmt.Println("not known command")
		}
	}
}
