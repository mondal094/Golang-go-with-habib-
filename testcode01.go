package main

import "fmt"

// হায়ার অর্ডার ফাংশন, যা ডিসকাউন্ট ফাংশন গ্রহণ করে
func discountCalculator(price float64, discountFunc func(float64) float64) float64 {
	return discountFunc(price)
}

// ডিসকাউন্ট ফাংশনসমূহ
func flatDiscount(price float64) float64 {
	return price - 50 // নির্দিষ্ট ৫০ টাকা ডিসকাউন্ট
}

func percentageDiscount(price float64) float64 {
	return price * 0.90 // ১০% ডিসকাউন্ট
}

func main() {
	originalPrice := 500.0

	finalPriceFlat := discountCalculator(originalPrice, flatDiscount)
	fmt.Println("ফ্ল্যাট ডিসকাউন্টের পর দাম:", finalPriceFlat) // আউটপুট: 450

	finalPricePercentage := discountCalculator(originalPrice, percentageDiscount)
	fmt.Println("শতকরা ডিসকাউন্টের পর দাম:", finalPricePercentage) // আউটপুট: 450
}
