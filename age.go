package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Age 是拆开的年龄，年月天分别算，不是简单除 365
type Age struct {
	Years  int
	Months int
	Days   int
}

func (a Age) String() string {
	return fmt.Sprintf("%d 岁 %d 个月 %d 天", a.Years, a.Months, a.Days)
}

var errFuture = errors.New("出生日期在未来，算不出年龄")

// ParseDate 支持 2006-01-02、2006/01/02、20060102 三种写法
func ParseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "2006/01/02", "20060102"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("看不懂的日期: %q（试试 2000-01-02）", s)
}

// Calc 算 from 到 to 之间的年龄。
// 别用「差值+借位」那套，1 月 31 日到 3 月 1 日借哪个月的天数都能借错。
// 稳的办法是先尽量往 from 上加整月，加不动了剩下的直接数天数。
func Calc(from, to time.Time) (Age, error) {
	from = truncate(from)
	to = truncate(to)
	if from.After(to) {
		return Age{}, errFuture
	}
	months := (to.Year()-from.Year())*12 + int(to.Month()) - int(from.Month())
	if months > 0 && addMonths(from, months).After(to) {
		months-- // 加多了，退一个月
	}
	anchor := addMonths(from, months)
	days := int(to.Sub(anchor).Hours() / 24)
	return Age{months / 12, months % 12, days}, nil
}

// addMonths 加月份，日期溢出时压到当月最后一天。
// time.AddDate 会把 1 月 31 加一个月变成 3 月 3 日，那不是我们要的。
func addMonths(t time.Time, n int) time.Time {
	total := int(t.Month()) - 1 + n
	y := t.Year() + total/12
	m := time.Month(total%12 + 1)
	if total < 0 && total%12 != 0 {
		y--
		m = time.Month(total%12 + 13)
	}
	d := t.Day()
	if last := daysInMonth(time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)); d > last {
		d = last
	}
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// TotalDays 活了多少天，整天数
func TotalDays(from, to time.Time) (int, error) {
	from, to = truncate(from), truncate(to)
	if from.After(to) {
		return 0, errFuture
	}
	return int(to.Sub(from).Hours() / 24), nil
}

// NextBirthday 下一个生日的日期和还剩几天。
// 2 月 29 出生的人平年没有生日，这里按 3 月 1 日算。
func NextBirthday(birth, now time.Time) (time.Time, int) {
	birth, now = truncate(birth), truncate(now)
	next := birthdayIn(birth, now.Year())
	if next.Before(now) {
		next = birthdayIn(birth, now.Year()+1)
	}
	return next, int(next.Sub(now).Hours() / 24)
}

func birthdayIn(birth time.Time, year int) time.Time {
	m, d := birth.Month(), birth.Day()
	if m == time.February && d == 29 && !isLeap(year) {
		return time.Date(year, time.March, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(year, m, d, 0, 0, 0, 0, time.UTC)
}

// Milestone 是「活到第 N 天」这类整数关口
type Milestone struct {
	Label string
	Date  time.Time
	Days  int // 距今还有几天，负数表示已经过了
}

var milestoneDays = []int{1000, 5000, 10000, 20000, 25000, 30000}

// Milestones 返回几个天数关口，只给还没到的，最多 limit 个
func Milestones(birth, now time.Time, limit int) []Milestone {
	birth, now = truncate(birth), truncate(now)
	var out []Milestone
	for _, n := range milestoneDays {
		date := birth.AddDate(0, 0, n)
		if date.Before(now) {
			continue
		}
		out = append(out, Milestone{
			Label: fmt.Sprintf("第 %d 天", n),
			Date:  date,
			Days:  int(date.Sub(now).Hours() / 24),
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

// Zodiac 十二生肖，1900 年是鼠年，往前的年份取模会变负数，得掰回来
func Zodiac(year int) string {
	names := []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}
	i := (year - 1900) % 12
	if i < 0 {
		i += 12
	}
	return names[i]
}

// Constellation 星座，按每月的分界日切
func Constellation(t time.Time) string {
	edges := []int{20, 19, 21, 20, 21, 22, 23, 23, 23, 24, 23, 22}
	names := []string{"水瓶", "双鱼", "白羊", "金牛", "双子", "巨蟹",
		"狮子", "处女", "天秤", "天蝎", "射手", "摩羯"}
	m := int(t.Month())
	if t.Day() < edges[m-1] {
		// 分界日之前算上个月的星座，1 月要绕回 12 月
		m--
		if m == 0 {
			m = 12
		}
	}
	return names[m-1] + "座"
}

func truncate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func daysInMonth(t time.Time) int {
	// 下个月 1 号往前退一天就是本月最后一天
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func isLeap(y int) bool {
	return y%4 == 0 && (y%100 != 0 || y%400 == 0)
}
