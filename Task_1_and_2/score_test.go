package main

import "testing"

func TestGetScore_ExactMatch(t *testing.T) {
	stamps := []ScoreStamp{
		{Offset: 0, Score: Score{0, 0}},
		{Offset: 10, Score: Score{1, 0}},
		{Offset: 20, Score: Score{1, 1}},
	}
	got := getScore(stamps, 10)
	want := Score{1, 0}
	if got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestGetScore_BetweenOffsets(t *testing.T) {
	stamps := []ScoreStamp{
		{Offset: 0, Score: Score{0, 0}},
		{Offset: 10, Score: Score{1, 0}},
		{Offset: 20, Score: Score{1, 1}},
	}
	got := getScore(stamps, 15)
	want := Score{1, 0} // берём последний <= 15
	if got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestGetScore_BeforeFirst(t *testing.T) {
	stamps := []ScoreStamp{
		{Offset: 5, Score: Score{0, 1}},
		{Offset: 10, Score: Score{1, 1}},
	}
	got := getScore(stamps, 0)
	want := Score{0, 1} // вернётся первый, так как 0 < 5
	if got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestGetScore_AfterLast(t *testing.T) {
	stamps := []ScoreStamp{
		{Offset: 0, Score: Score{0, 0}},
		{Offset: 30, Score: Score{2, 1}},
	}
	got := getScore(stamps, 100)
	want := Score{2, 1} // вернётся последний
	if got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestGetScore_EmptyList(t *testing.T) {
	stamps := []ScoreStamp{}
	// тут можно решить, что вернём "нулевой" счёт
	// либо обработаем как панику/ошибку
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic on empty input, got no panic")
		}
	}()
	_ = getScore(stamps, 5)
}
