package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	today := flag.String("today", "", "把「今天」换成指定日期，方便测试")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: agecalc <出生日期> [参照日期]")
		fmt.Fprintln(os.Stderr, "  日期格式: 2000-01-02 / 2000/01/02 / 20000102")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(2)
	}

	birth, err := ParseDate(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	now := truncate(time.Now())
	ref := ""
	if len(args) > 1 {
		ref = args[1]
	} else if *today != "" {
		ref = *today
	}
	if ref != "" {
		now, err = ParseDate(ref)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	age, err := Calc(birth, now)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	days, _ := TotalDays(birth, now)

	fmt.Printf("出生: %s（%s年 %s）\n", birth.Format("2006-01-02"),
		Zodiac(birth.Year()), Constellation(birth))
	fmt.Printf("参照: %s\n", now.Format("2006-01-02"))
	fmt.Printf("年龄: %s\n", age)
	fmt.Printf("共活: %d 天\n", days)

	nb, left := NextBirthday(birth, now)
	if left == 0 {
		fmt.Println("生日: 就是今天，生日快乐")
	} else {
		fmt.Printf("生日: %s，还有 %d 天\n", nb.Format("2006-01-02"), left)
	}

	ms := Milestones(birth, now, 3)
	if len(ms) > 0 {
		fmt.Println("即将到来的天数关口:")
		for _, m := range ms {
			fmt.Printf("  %s  %s（%d 天后）\n", m.Label, m.Date.Format("2006-01-02"), m.Days)
		}
	}
}
