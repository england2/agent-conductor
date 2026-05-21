package main

import (
	"math"
	"math/big"
	"strings"
)

const (
	chudnovskyDigitsPerTerm = 14.181647462725477
	chudnovskyMultiplier    = 426880
	chudnovskyC             = 10005
	chudnovskyA             = 13591409
	chudnovskyB             = 545140134
	decimalGuardDigits      = 10
)

var chudnovskyC3Over24 = big.NewInt(10939058860032000)

type splitResult struct {
	p *big.Int
	q *big.Int
	t *big.Int
}

// CalculatePi returns pi truncated to digitsAfterDecimal decimal places.
func CalculatePi(digitsAfterDecimal int) string {
	scaleDigits := digitsAfterDecimal + decimalGuardDigits
	terms := termsForDigits(scaleDigits)

	split := binarySplit(0, terms)
	scale := pow10(scaleDigits)
	scaledSqrt := integerSqrt(new(big.Int).Mul(big.NewInt(chudnovskyC), new(big.Int).Mul(scale, scale)))

	numerator := new(big.Int).Mul(split.q, big.NewInt(chudnovskyMultiplier))
	numerator.Mul(numerator, scaledSqrt)

	scaledPi := numerator.Quo(numerator, split.t)
	scaledPi.Quo(scaledPi, pow10(decimalGuardDigits))

	return formatScaledDecimal(scaledPi, digitsAfterDecimal)
}

func termsForDigits(digits int) int {
	terms := int(math.Ceil(float64(digits)/chudnovskyDigitsPerTerm)) + 1
	if terms < 1 {
		return 1
	}

	return terms
}

func binarySplit(start int, end int) splitResult {
	if end-start == 1 {
		return chudnovskyTerm(start)
	}

	mid := start + (end-start)/2
	left := binarySplit(start, mid)
	right := binarySplit(mid, end)

	p := new(big.Int).Mul(left.p, right.p)
	q := new(big.Int).Mul(left.q, right.q)

	leftT := new(big.Int).Mul(right.q, left.t)
	rightT := new(big.Int).Mul(left.p, right.t)
	t := leftT.Add(leftT, rightT)

	return splitResult{p: p, q: q, t: t}
}

func chudnovskyTerm(term int) splitResult {
	if term == 0 {
		return splitResult{
			p: big.NewInt(1),
			q: big.NewInt(1),
			t: big.NewInt(chudnovskyA),
		}
	}

	k := int64(term)
	p := big.NewInt(6*k - 5)
	p.Mul(p, big.NewInt(2*k-1))
	p.Mul(p, big.NewInt(6*k-1))

	q := big.NewInt(k)
	q.Mul(q, big.NewInt(k))
	q.Mul(q, big.NewInt(k))
	q.Mul(q, chudnovskyC3Over24)

	t := big.NewInt(chudnovskyB)
	t.Mul(t, big.NewInt(k))
	t.Add(t, big.NewInt(chudnovskyA))
	t.Mul(t, p)
	if term%2 == 1 {
		t.Neg(t)
	}

	return splitResult{p: p, q: q, t: t}
}

func integerSqrt(value *big.Int) *big.Int {
	if value.Sign() < 0 {
		panic("integerSqrt called with negative value")
	}

	return new(big.Int).Sqrt(value)
}

func pow10(exponent int) *big.Int {
	if exponent == 0 {
		return big.NewInt(1)
	}

	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exponent)), nil)
}

func formatScaledDecimal(scaledValue *big.Int, digitsAfterDecimal int) string {
	digits := scaledValue.String()
	if digitsAfterDecimal == 0 {
		return digits
	}

	if len(digits) <= digitsAfterDecimal {
		digits = strings.Repeat("0", digitsAfterDecimal-len(digits)+1) + digits
	}

	decimalStart := len(digits) - digitsAfterDecimal
	return digits[:decimalStart] + "." + digits[decimalStart:]
}
