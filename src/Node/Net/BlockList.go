package blocklist

func AddAddressImpl(_ any, _ any, _ string)      {}
func AddRangeImpl(_ any, _ any, _ any, _ any)    {}
func AddSubnetImpl(_ any, _ any, _ int64, _ any) {}
func CheckImpl(_ any, _ any, _ any) bool         { return false }
func RulesImpl(_ any) []string                   { return []string{} }
