package etiquette

import "strings"

type robotsRule struct {
	allow   bool
	pattern string
	line    string
}

type robotsGroup struct {
	agents []string
	rules  []robotsRule
}

type robotsRules []robotsRule

func parseRobots(body, token string) robotsRules {
	var groups []*robotsGroup
	var current *robotsGroup
	afterAgent := false
	for _, raw := range strings.Split(strings.TrimPrefix(body, "\xef\xbb\xbf"), "\n") {
		line := strings.TrimSpace(stripRobotsComment(raw))
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "user-agent":
			if !afterAgent {
				current = &robotsGroup{}
				groups = append(groups, current)
			}
			current.agents = append(current.agents, strings.ToLower(value))
			afterAgent = true
		case "allow":
			current = addRobotsRule(current, true, value, line)
			afterAgent = false
		case "disallow":
			current = addRobotsRule(current, false, value, line)
			afterAgent = false
		}
	}
	return selectRobotsRules(groups, strings.ToLower(token))
}

func stripRobotsComment(line string) string {
	if at := strings.IndexByte(line, '#'); at >= 0 {
		return line[:at]
	}
	return line
}

func addRobotsRule(group *robotsGroup, allow bool, pattern, line string) *robotsGroup {
	if group != nil && pattern != "" {
		group.rules = append(group.rules, robotsRule{allow: allow, pattern: pattern, line: line})
	}
	return group
}

func selectRobotsRules(groups []*robotsGroup, token string) robotsRules {
	for _, agent := range []string{token, "*"} {
		var rules robotsRules
		matched := false
		for _, group := range groups {
			if hasAgent(group, agent) {
				matched = true
				rules = append(rules, group.rules...)
			}
		}
		if matched {
			return rules
		}
	}
	return nil
}

func hasAgent(group *robotsGroup, agent string) bool {
	for _, candidate := range group.agents {
		if candidate == agent {
			return true
		}
	}
	return false
}

func (rules robotsRules) blocking(path string) (string, bool) {
	var best robotsRule
	found := false
	for _, rule := range rules {
		if !matchRobotsPattern(rule.pattern, path) {
			continue
		}
		longer := len(rule.pattern) > len(best.pattern)
		tieForAllow := len(rule.pattern) == len(best.pattern) && rule.allow && !best.allow
		if !found || longer || tieForAllow {
			best, found = rule, true
		}
	}
	if !found || best.allow {
		return "", false
	}
	return best.line, true
}

func matchRobotsPattern(pattern, path string) bool {
	anchored := strings.HasSuffix(pattern, "$")
	parts := strings.Split(strings.TrimSuffix(pattern, "$"), "*")
	if !strings.HasPrefix(path, parts[0]) {
		return false
	}
	path = path[len(parts[0]):]
	for i, part := range parts[1:] {
		if anchored && i == len(parts)-2 {
			return strings.HasSuffix(path, part)
		}
		at := strings.Index(path, part)
		if at < 0 {
			return false
		}
		path = path[at+len(part):]
	}
	return !anchored || path == ""
}
