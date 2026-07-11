package main

import (
	"fmt"
	"sort"
	"strings"
)

type Teacher struct {
	FirstName        string
	LastName         string
	Age              int
	Email            string
	CanTeachSubjects map[string]struct{}
	AssignedSubjects map[string]struct{}
}

func newSet(items ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}

func intersect(a, b map[string]struct{}) map[string]struct{} {
	result := make(map[string]struct{})
	for item := range a {
		if _, ok := b[item]; ok {
			result[item] = struct{}{}
		}
	}
	return result
}

func createSchedule(subjects map[string]struct{}, teachers []*Teacher) []*Teacher {
	uncovered := make(map[string]struct{}, len(subjects))
	for s := range subjects {
		uncovered[s] = struct{}{}
	}

	var schedule []*Teacher

	for len(uncovered) > 0 {
		var best *Teacher
		var bestCoverage map[string]struct{}

		for _, teacher := range teachers {
			coverage := intersect(teacher.CanTeachSubjects, uncovered)
			if len(coverage) > len(bestCoverage) ||
				(len(coverage) == len(bestCoverage) && len(coverage) > 0 && best != nil && teacher.Age < best.Age) {
				best = teacher
				bestCoverage = coverage
			}
		}

		if best == nil || len(bestCoverage) == 0 {
			fmt.Println("Неможливо покрити всі предмети наявними викладачами.")
			return nil
		}

		best.AssignedSubjects = bestCoverage
		schedule = append(schedule, best)
		for s := range bestCoverage {
			delete(uncovered, s)
		}
	}

	return schedule
}

func sortedSubjects(set map[string]struct{}) []string {
	subjects := make([]string, 0, len(set))
	for s := range set {
		subjects = append(subjects, s)
	}
	sort.Strings(subjects)
	return subjects
}

func main() {
	subjects := newSet("Математика", "Фізика", "Хімія", "Інформатика", "Біологія")

	teachers := []*Teacher{
		{FirstName: "Олександр", LastName: "Іваненко", Age: 45, Email: "o.ivanenko@example.com", CanTeachSubjects: newSet("Математика", "Фізика")},
		{FirstName: "Марія", LastName: "Петренко", Age: 38, Email: "m.petrenko@example.com", CanTeachSubjects: newSet("Хімія")},
		{FirstName: "Сергій", LastName: "Коваленко", Age: 50, Email: "s.kovalenko@example.com", CanTeachSubjects: newSet("Інформатика", "Математика")},
		{FirstName: "Наталія", LastName: "Шевченко", Age: 29, Email: "n.shevchenko@example.com", CanTeachSubjects: newSet("Біологія", "Хімія")},
		{FirstName: "Дмитро", LastName: "Бондаренко", Age: 35, Email: "d.bondarenko@example.com", CanTeachSubjects: newSet("Фізика", "Інформатика")},
		{FirstName: "Олена", LastName: "Гриценко", Age: 42, Email: "o.grytsenko@example.com", CanTeachSubjects: newSet("Біологія")},
	}

	schedule := createSchedule(subjects, teachers)

	if schedule != nil {
		fmt.Println("Розклад занять:")
		for _, teacher := range schedule {
			fmt.Printf("%s %s, %d років, email: %s\n", teacher.FirstName, teacher.LastName, teacher.Age, teacher.Email)
			fmt.Printf("   Викладає предмети: %s\n\n", strings.Join(sortedSubjects(teacher.AssignedSubjects), ", "))
		}
	} else {
		fmt.Println("Неможливо покрити всі предмети наявними викладачами.")
	}
}
