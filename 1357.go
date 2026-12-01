type Cashier struct {
	n int
	d int
	c int
	p map[int]int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	var obj Cashier
	obj.n = n
	obj.d = discount
	obj.p = make(map[int]int)

	var i int
	for i = 0; i < len(products); i++ {
		obj.p[products[i]] = prices[i]
	}

	return obj
}

func (c *Cashier) GetBill(product []int, amount []int) float64 {
	c.c++

	var bill int
	bill = 0

	var i int
	for i = 0; i < len(product); i++ {
		bill += c.p[product[i]] * amount[i]
	}

	if c.c%c.n == 0 {
		return float64(bill*(100-c.d)) / 100.0
	}

	return float64(bill)
}
