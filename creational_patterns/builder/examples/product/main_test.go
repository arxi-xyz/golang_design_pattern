package main

type OrderItem map[string]int

type Order struct {
	orderType string
	total     int
	item      OrderItem
	userId    int
}

type Builder interface {
	setOrderType(string) Builder
	setTotal(int) Builder
	setItem(item OrderItem) Builder
	setUserId(int) Builder
	reset() Builder
	returnOrder() Order
}

/* Builders */

type SaleOrder struct {
	order Order
}

func (r *SaleOrder) returnOrder() Order {
	return r.order
}

func (r *SaleOrder) setOrderType(OrderType string) Builder {
	r.order.orderType = OrderType
	return r
}
func (r *SaleOrder) setTotal(total int) Builder {
	r.order.total = total
	return r
}
func (r *SaleOrder) setItem(OrderItem OrderItem) Builder {
	r.order.item = OrderItem
	return r
}
func (r *SaleOrder) setUserId(userId int) Builder {
	r.order.userId = userId
	return r
}
func (r *SaleOrder) reset() Builder {
	r.order = Order{}
	return r
}

/* Logics in Bug order and sale order can be different but for simplifying I used same logic */

type BuyOrder struct {
	order Order
}

func (r *BuyOrder) setOrderType(OrderType string) Builder {
	r.order.orderType = OrderType
	return r
}
func (r *BuyOrder) setTotal(total int) Builder {
	r.order.total = total
	return r
}
func (r *BuyOrder) setItem(OrderItem OrderItem) Builder {
	r.order.item = OrderItem
	return r
}
func (r *BuyOrder) setUserId(userId int) Builder {
	r.order.userId = userId
	return r
}
func (r *BuyOrder) reset() Builder {
	r.order = Order{}
	return r
}

func (r *BuyOrder) returnOrder() Order {
	return r.order
}

/* 			Director	  */

type OrderDirector struct {
	Builder Builder
}

func NewOrderDirector(Builder Builder) OrderDirector {
	return OrderDirector{Builder: Builder}
}

func (d OrderDirector) ConstructSaleOrder(item OrderItem, total, userId int) Order {
	return d.Builder.setOrderType("sale").setItem(item).setTotal(total).setUserId(userId).returnOrder()
}
