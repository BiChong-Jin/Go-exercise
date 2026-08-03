package gross

// Units stores the Gross Store unit measurements.
func Units() map[string]int {
	units := map[string]int{}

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
	bill := map[string]int{}

    return bill
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
	_, exist := units[unit]
    if !exist {
        return false
    }

    _, exists := bill[item]
    if !exists {
        bill[item] = units[unit]
    } else {
        bill[item] += units[unit]
    }

    return true
    
    
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
	_, exisit := bill[item]
    if !exisit {
        return false
    }

    _, exisit1 := units[unit]
    if !exisit1 {
        return false
    }

    newQuantity := bill[item] - units[unit]
    if newQuantity < 0 {
        return false
    } 

    if newQuantity == 0 {
        delete(bill, item)
        return true
    }

    bill[item] = newQuantity
    return true
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {
	_, exisit := bill[item]
    if !exisit {
        return 0, false
    }

    return bill[item], true
}
