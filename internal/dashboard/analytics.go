package dashboard

import "sort"

// ─── analytics ───────────────────────────────────────────────────────────────

func analytics(path string) obj {
	rows := jsonlArray(path)

	// per_skill: group by skill (default "unknown"), aggregate, sort by runs desc.
	skillKeys := map[string]*obj{}
	var skillOrder []string
	for _, r := range rows {
		m, _ := r.(map[string]interface{})
		sk := strOr(m["skill"], "unknown")
		e := skillKeys[sk]
		if e == nil {
			ne := obj{"skill": sk, "runs": 0, "total_s": 0.0, "success": 0, "error": 0}
			skillKeys[sk] = &ne
			e = &ne
			skillOrder = append(skillOrder, sk)
		}
		(*e)["runs"] = (*e)["runs"].(int) + 1
		(*e)["total_s"] = (*e)["total_s"].(float64) + numOr(m["duration_s"], 0)
		switch strOr(m["outcome"], "") {
		case "success":
			(*e)["success"] = (*e)["success"].(int) + 1
		case "error":
			(*e)["error"] = (*e)["error"].(int) + 1
		}
	}
	sort.Strings(skillOrder)
	perSkill := arr{}
	for _, k := range skillOrder {
		perSkill = append(perSkill, *skillKeys[k])
	}
	sort.SliceStable(perSkill, func(i, j int) bool {
		return perSkill[i].(obj)["runs"].(int) > perSkill[j].(obj)["runs"].(int)
	})

	// per_day: group by ts[0:10], count, sort by day asc.
	dayCount := map[string]int{}
	for _, r := range rows {
		m, _ := r.(map[string]interface{})
		ts := strOr(m["ts"], "")
		if len(ts) > 10 {
			ts = ts[:10]
		}
		dayCount[ts]++
	}
	perDay := arr{}
	for _, d := range sortedStringKeys(dayCount) {
		perDay = append(perDay, obj{"day": d, "runs": dayCount[d]})
	}

	// outcome: group by outcome (default "unknown"), count, sort by count desc.
	outCount := map[string]int{}
	for _, r := range rows {
		m, _ := r.(map[string]interface{})
		outCount[strOr(m["outcome"], "unknown")]++
	}
	outcome := arr{}
	for _, oc := range sortedStringKeys(outCount) {
		outcome = append(outcome, obj{"outcome": oc, "count": outCount[oc]})
	}
	sort.SliceStable(outcome, func(i, j int) bool {
		return outcome[i].(obj)["count"].(int) > outcome[j].(obj)["count"].(int)
	})

	return obj{"rows": rows, "per_skill": perSkill, "per_day": perDay, "outcome": outcome}
}
