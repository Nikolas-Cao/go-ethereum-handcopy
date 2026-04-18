// Copyright 2014 The go-ethereum Authors
// 本文件是 go-ethereum 库的一部分。
//
// go-ethereum 库基于 GNU 宽松通用公共许可证（GNU LGPL）第 3 版发布，
// 你可以在遵守该许可证条款的前提下重新分发和修改本程序。
//
// 本程序按现状提供，不附带任何明示或默示担保；
// 包括但不限于适销性或特定用途适用性的担保。
// 详情请参阅 GNU 宽松通用公共许可证。
//
// 你应当已随本程序收到 GNU 宽松通用公共许可证副本；
// 若未收到，请访问 <http://www.gnu.org/licenses/>。
package common

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// PrettyDuration 以更紧凑的人类可读形式展示时长。
type PrettyDuration time.Duration

var prettyDurationRe = regexp.MustCompile(`\.[0-9]{4,}`)

// String 返回该值的字符串表示。
func (d PrettyDuration) String() string {
	label := time.Duration(d).String()
	if match := prettyDurationRe.FindString(label); len(match) > 4 {
		label = strings.Replace(label, match, match[:4], 1)
	}
	return label
}

// PrettyAge 以近似时间单位展示已过去时长。
type PrettyAge time.Time

var ageUnits = []struct {
	Size   time.Duration
	Symbol string
}{
	{12 * 30 * 24 * time.Hour, "y"},
	{30 * 24 * time.Hour, "mo"},
	{7 * 24 * time.Hour, "w"},
	{24 * time.Hour, "d"},
	{time.Hour, "h"},
	{time.Minute, "m"},
	{time.Second, "s"},
}

// String 返回该值的字符串表示。
func (t PrettyAge) String() string {
	diff := time.Since(time.Time(t))
	if diff < time.Second {
		return "0"
	}
	result, prec := "", 0

	for _, unit := range ageUnits {
		if diff >= unit.Size {
			result = fmt.Sprintf("%s%d%s", result, diff/unit.Size, unit.Symbol)
			diff %= unit.Size

			if prec += 1; prec >= 3 {
				break
			}
		}
	}
	return result
}
