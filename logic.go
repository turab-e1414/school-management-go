package main

func gradeFor(score float64) (string, float64) {
	switch {
	case score >= 80:
		return "A+", 5.0
	case score >= 70:
		return "A", 4.0
	case score >= 60:
		return "A-", 3.5
	case score >= 50:
		return "B", 3.0
	case score >= 40:
		return "C", 2.0
	case score >= 33:
		return "D", 1.0
	}
	return "F", 0
}

func gpaFor(marks []Mark) float64 {
	if len(marks) == 0 {
		return 0
	}
	sum := 0.0
	for _, m := range marks {
		g, p := gradeFor(m.Score)
		if g == "F" {
			return 0
		}
		sum += p
	}
	return sum / float64(len(marks))
}