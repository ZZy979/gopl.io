// Issues prints a table of GitHub issues matching the search terms,
// and reports the results in age categories (e.g. less than a month old,
// less than a year old, and more than a year old).
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"gopl.io/ch4/github"
)

const (
	LessThanAMonth = "Less than a month"
	LessThanAYear  = "Less than a year"
	MoreThanAYear  = "More than a year"
)

func main() {
	result, err := github.SearchIssues(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	ageIssuesMap := make(map[string][]*github.Issue)
	for _, item := range result.Items {
		category := ageCategory(item)
		ageIssuesMap[category] = append(ageIssuesMap[category], item)
	}

	categories := []string{LessThanAMonth, LessThanAYear, MoreThanAYear}
	for _, category := range categories {
		fmt.Println(category)
		for _, issue := range ageIssuesMap[category] {
			fmt.Printf("#%-6d %s %9.9s %.55s\n", issue.Number,
				issue.CreatedAt.Format("2006-01-02"), issue.User.Login, issue.Title)
		}
		fmt.Println()
	}
}

func ageCategory(issue *github.Issue) string {
	age := time.Since(issue.CreatedAt).Hours() / 24
	switch {
	case age < 30:
		return LessThanAMonth
	case age < 365:
		return LessThanAYear
	default:
		return MoreThanAYear
	}
}
