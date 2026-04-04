package gross

// Units stores the Gross Store unit measurements.
func Units() map[string]int {
  var units = make(map[string]int)
  units["quarter_of_a_dozen"] = 3
  units["half_of_a_dozen"] = 6
  units["dozen"] = 12
  units["small_gross"] = 120
  units["gross"] = 144
  units["great_gross"] = 1728

  return units
}

// NewBill creates a new bill.
func NewBill() map[string]int {
  return make(map[string]int)
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
  num, exists := units[unit]
  if !exists {
    return false
  }
  bill[item] += num
  return true
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
  numItems, exists := bill[item]
  if !exists {
    return false
  }
  numToRemove, exists := units[unit]
  if !exists {
    return false
  }
  switch {
  case numItems - numToRemove < 0:
  return false
  case numItems - numToRemove == 0:
  delete(bill, item)
  case numItems - numToRemove > 0:
  bill[item] = numItems - numToRemove
  }
  return true
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {
  num, exists := bill[item]
  return num, exists
}
