package parser

import (
	"reflect"
	"strings"
	"testing"
)

func TestExtractAchievementIDsFromCSSSelectorInDocumentOrder(t *testing.T) {
	html := `<section>
		<div class="ignored" data-id="1"></div>
		<div class="achieves-dock-item" data-id="42"><span>Nested title</span></div>
		<article><button class="achieves-dock-item extra-class" data-id="77">Send</button></article>
		<div class="achieves-dock-item" data-id="105"></div>
	</section>`

	ids, err := ExtractAchievementIDs(html)
	if err != nil {
		t.Fatalf("ExtractAchievementIDs returned error: %v", err)
	}

	want := []int{42, 77, 105}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("IDs = %v, want %v", ids, want)
	}
}

func TestExtractAchievementsIncludesNames(t *testing.T) {
	html := `<section>
		<div class="achieves-dock-item" data-id="42"><span>Great collaborator</span></div>
		<div class="achieves-dock-item" data-id="77">
			<span>
				Fast
				<br>
				Helper
			</span>
		</div>
		<div class="achieves-dock-item" data-id="105"></div>
	</section>`

	achievements, err := ExtractAchievements(html)
	if err != nil {
		t.Fatalf("ExtractAchievements returned error: %v", err)
	}

	want := []Achievement{
		{ID: 42, Name: "Great collaborator"},
		{ID: 77, Name: "Fast Helper"},
		{ID: 105, Name: "Achievement #105"},
	}
	if !reflect.DeepEqual(achievements, want) {
		t.Fatalf("Achievements = %#v, want %#v", achievements, want)
	}
}

func TestExtractAchievementIDsReturnsEmptySliceWhenNoItemsFound(t *testing.T) {
	ids, err := ExtractAchievementIDs(`<div class="ignored" data-id="42"></div>`)
	if err != nil {
		t.Fatalf("ExtractAchievementIDs returned error: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("IDs = %v, want empty slice", ids)
	}
}

func TestExtractEmployeesFromSearchHTML(t *testing.T) {
	html := `<div class="worker-popup-span" data-id="1000001" data-order="135">
		<div class="worker-user-item">
			<a class="worker-user-name ellipsis">
				Alex<br />
				Example
			</a>
			<span class="worker-user-post ellipsis">
				Example Engineer&nbsp;
			</span>
		</div>
	</div>
	<div class="worker-popup-span" data-id="1000002">
		<a class="worker-user-name ellipsis">Jordan Example</a>
		<span class="worker-user-post ellipsis">Engineer</span>
	</div>`

	employees, err := ExtractEmployees(html)
	if err != nil {
		t.Fatalf("ExtractEmployees returned error: %v", err)
	}

	want := []Employee{
		{ID: 1000001, Name: "Alex Example", Post: "Example Engineer"},
		{ID: 1000002, Name: "Jordan Example", Post: "Engineer"},
	}
	if !reflect.DeepEqual(employees, want) {
		t.Fatalf("Employees = %#v, want %#v", employees, want)
	}
}

func TestExtractEmployeesRejectsInvalidDataID(t *testing.T) {
	_, err := ExtractEmployees(`<div class="worker-popup-span" data-id="nope"></div>`)
	if err == nil {
		t.Fatal("ExtractEmployees returned nil error")
	}
	if !strings.Contains(err.Error(), "employee data-id") {
		t.Fatalf("Error = %q, want mention of employee data-id", err)
	}
}

func TestExtractAchievementIDsRejectsInvalidDataID(t *testing.T) {
	_, err := ExtractAchievementIDs(`<div class="achieves-dock-item" data-id="not-a-number"></div>`)
	if err == nil {
		t.Fatal("ExtractAchievementIDs returned nil error")
	}
	if !strings.Contains(err.Error(), "data-id") {
		t.Fatalf("Error = %q, want mention of data-id", err)
	}
}

func TestExtractAchievementIDsRejectsZeroDataID(t *testing.T) {
	_, err := ExtractAchievementIDs(`<div class="achieves-dock-item" data-id="0"></div>`)
	if err == nil {
		t.Fatal("ExtractAchievementIDs returned nil error")
	}
	if !strings.Contains(err.Error(), "greater than 0") {
		t.Fatalf("Error = %q, want greater than 0 validation", err)
	}
}
