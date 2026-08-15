package main

import (
	"testing"
	"time"
)

func d(s string) time.Time {
	t, err := ParseDate(s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCalc(t *testing.T) {
	cases := []struct {
		from, to   string
		y, m, days int
	}{
		{"2000-01-01", "2000-01-01", 0, 0, 0},
		{"2000-01-01", "2001-01-01", 1, 0, 0},
		{"2000-01-31", "2000-03-01", 0, 1, 1},   // 借的是 2 月的 29 天
		{"1999-01-31", "1999-03-01", 0, 1, 1},   // 平年 2 月 28 天
		{"2000-12-31", "2001-01-01", 0, 0, 1},   // 跨年借月
		{"1990-05-20", "2026-08-15", 36, 2, 26}, // 普通情况
		{"2000-02-29", "2001-02-28", 1, 0, 0},   // 闰日出生，平年压到 2/28 算满一年
		{"2000-01-31", "2000-02-29", 0, 1, 0},   // 加一月压到月末，正好整月
		{"2000-03-31", "2000-04-30", 0, 1, 0},
		{"2000-01-31", "2001-01-30", 0, 11, 30}, // 差一天不满一年
	}
	for _, c := range cases {
		got, err := Calc(d(c.from), d(c.to))
		if err != nil {
			t.Fatalf("%s→%s: %v", c.from, c.to, err)
		}
		if got.Years != c.y || got.Months != c.m || got.Days != c.days {
			t.Errorf("%s→%s: 得到 %v，想要 %d/%d/%d", c.from, c.to, got, c.y, c.m, c.days)
		}
	}
}

func TestCalcFuture(t *testing.T) {
	if _, err := Calc(d("2030-01-01"), d("2026-01-01")); err == nil {
		t.Fatal("出生日期在未来应该报错")
	}
}

func TestTotalDays(t *testing.T) {
	got, err := TotalDays(d("2000-01-01"), d("2000-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	if got != 365 { // 2000 是闰年
		t.Errorf("得到 %d，想要 365", got)
	}
}

func TestNextBirthday(t *testing.T) {
	// 今天就是生日
	nb, left := NextBirthday(d("1990-08-15"), d("2026-08-15"))
	if left != 0 || nb.Format("2006-01-02") != "2026-08-15" {
		t.Errorf("生日当天: %v %d", nb, left)
	}
	// 今年已过，顺延到明年
	nb, left = NextBirthday(d("1990-01-01"), d("2026-08-15"))
	if nb.Format("2006-01-02") != "2027-01-01" || left != 139 {
		t.Errorf("顺延: %v %d", nb.Format("2006-01-02"), left)
	}
	// 2 月 29 出生，平年按 3 月 1 日
	nb, _ = NextBirthday(d("2000-02-29"), d("2026-01-01"))
	if nb.Format("2006-01-02") != "2026-03-01" {
		t.Errorf("闰日生日: %v", nb.Format("2006-01-02"))
	}
	// 闰年就是当天
	nb, _ = NextBirthday(d("2000-02-29"), d("2028-01-01"))
	if nb.Format("2006-01-02") != "2028-02-29" {
		t.Errorf("闰年生日: %v", nb.Format("2006-01-02"))
	}
}

func TestMilestones(t *testing.T) {
	ms := Milestones(d("2000-01-01"), d("2026-08-15"), 2)
	if len(ms) != 2 {
		t.Fatalf("想要 2 个，得到 %d", len(ms))
	}
	// 2000-01-01 起第 10000 天
	want := d("2000-01-01").AddDate(0, 0, 10000).Format("2006-01-02")
	if ms[0].Date.Format("2006-01-02") != want {
		t.Errorf("第一个关口: %v，想要 %v", ms[0].Date.Format("2006-01-02"), want)
	}
	if ms[0].Days < 0 {
		t.Error("已经过去的关口不该出现")
	}
}

func TestZodiac(t *testing.T) {
	cases := map[int]string{1900: "鼠", 2000: "龙", 2026: "马", 1888: "鼠", 1899: "猪"}
	for y, want := range cases {
		if got := Zodiac(y); got != want {
			t.Errorf("%d 年: 得到 %s，想要 %s", y, got, want)
		}
	}
}

func TestConstellation(t *testing.T) {
	cases := map[string]string{
		"2000-01-01": "摩羯座", // 1 月分界前，绕回 12 月
		"2000-01-20": "水瓶座",
		"2000-03-21": "白羊座",
		"2000-12-22": "摩羯座",
		"2000-08-15": "狮子座",
	}
	for date, want := range cases {
		if got := Constellation(d(date)); got != want {
			t.Errorf("%s: 得到 %s，想要 %s", date, got, want)
		}
	}
}

func TestParseDate(t *testing.T) {
	for _, s := range []string{"2000-01-02", "2000/01/02", "20000102", " 2000-01-02 "} {
		got, err := ParseDate(s)
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		if got.Format("2006-01-02") != "2000-01-02" {
			t.Errorf("%q → %v", s, got)
		}
	}
	for _, s := range []string{"", "abc", "2000-13-01", "2000.01.02"} {
		if _, err := ParseDate(s); err == nil {
			t.Errorf("%q 应该解析失败", s)
		}
	}
}
