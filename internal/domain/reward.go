package domain

import "strings"

// SplitReward parses "Name ×N" (or "Name xN") into its item name and quantity, dropping
// thousands separators so "Credit ×50,000" and "Credit ×50000" compare equal. A reward
// without a numeric quantity returns its full text as the name and an empty quantity.
func SplitReward(reward string) (string, string) {
	reward = strings.TrimSpace(reward)
	index := strings.LastIndex(reward, " ×")
	marker := len(" ×")
	if index < 0 {
		index = strings.LastIndex(reward, " x")
		marker = len(" x")
	}
	if index < 0 {
		return reward, ""
	}
	quantity := strings.ReplaceAll(strings.TrimSpace(reward[index+marker:]), ",", "")
	if quantity == "" || strings.Trim(quantity, "0123456789") != "" {
		return reward, ""
	}
	return strings.TrimSpace(reward[:index]), quantity
}
