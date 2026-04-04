package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch card {
        case "ace":
        return 11
        case "ten":
        fallthrough
        case "jack":
        fallthrough
        case "queen":
        fallthrough
        case "king":
        return 10
        case "two":
        return 2
        case "three":
        return 3
        case "four":
        return 4
        case "five":
        return 5
        case "six":
        return 6
        case "seven":
        return 7
        case "eight":
        return 8
        case "nine":
        return 9
    }
    return 0
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
    c1 := ParseCard(card1)
    c2 := ParseCard(card2)
    hand := c1 + c2
    dc := ParseCard(dealerCard)
	switch {
        case hand > 21:
        return "P"
        case hand == 21 && dc < 10:
        return "W"
        case hand == 21 && dc >= 10:
        return "S"
        case hand <=20 && hand >=17:
        return "S"
        case hand >= 12 && hand <= 16 && dc < 7:
        return "S"
    }
    return "H"
}
