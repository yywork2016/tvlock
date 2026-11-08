// Package study 保存「学习计划」里与存储无关的纯规则：过关线、间隔重复排期、
// 星级奖励。参考 StudyOnTV docs/gameplay.md 的公开规则描述，独立实现，不含其代码。
package study

import "time"

// RequiredCorrect 把答对比例换算成「至少答对几题」，向上取整、至少 1 题、至多题量。
func RequiredCorrect(size int, ratio float64) int {
	if size <= 0 {
		return 0
	}
	if ratio <= 0 {
		ratio = 0.6
	}
	if ratio > 1 {
		ratio = 1
	}
	n := int(float64(size)*ratio + 0.999999)
	if n < 1 {
		n = 1
	}
	if n > size {
		n = size
	}
	return n
}

// ReviewDue 是 SM-2 的简化版，和 StudyOnTV 文档描述对齐：
//
//	初次答对约 1 天后再复习，再次答对约 6 天，之后随熟练度逐步延长；
//	答错后约 10 分钟进入待复习。
//
// level 0 表示新题/刚答错；每答对一次升一级，间隔按 6 天 × 2^(level-2) 增长，
// 封顶 60 天，避免几个月都不再出现。
func ReviewDue(now time.Time, level int, correct bool) (int, time.Time) {
	if !correct {
		return 0, now.Add(10 * time.Minute)
	}
	next := level + 1
	var d time.Duration
	switch {
	case next <= 1:
		d = 24 * time.Hour
	case next == 2:
		d = 6 * 24 * time.Hour
	default:
		days := 6
		for i := 2; i < next && days < 60; i++ {
			days *= 2
		}
		if days > 60 {
			days = 60
		}
		d = time.Duration(days) * 24 * time.Hour
	}
	return next, now.Add(d)
}

// RewardForCorrect 返回一道「普通任务里的题」答对后累计的奖励分钟数。
// 加练题不调用本函数（StudyOnTV 规定加练题不额外奖励时长）。
func RewardForCorrect(starRewardEnabled bool, starMinutes [5]int, stars int) int {
	if !starRewardEnabled {
		return 0
	}
	if stars < 1 || stars > 5 {
		stars = 3
	}
	return starMinutes[stars-1]
}

// GroupReward 返回一组任务的最终奖励：按星级累计则取累计值，
// 否则用固定组奖励；未通过的任务没有奖励。
func GroupReward(starRewardEnabled bool, accumulated, groupRewardMinutes int) int {
	if starRewardEnabled {
		return accumulated
	}
	return groupRewardMinutes
}

// PracticeAdded 计算累计答错后新产生多少道加练题，并返回剩余的错误累计。
// 关闭新增加练（threshold=0）时原样返回，已产生的待做题不会消失。
func PracticeAdded(wrongAccum, threshold, addCount int) (added, remain int) {
	if threshold <= 0 || addCount <= 0 || wrongAccum < threshold {
		return 0, wrongAccum
	}
	times := wrongAccum / threshold
	return times * addCount, wrongAccum % threshold
}

// UsesGroups 判断该模式是否按「每日 N 组」组织普通任务。
// 参数是模式字符串而非 store.StudyPlan：store 会 import 本包，避免循环依赖。
func UsesGroups(mode string) bool { return mode == "group" }
