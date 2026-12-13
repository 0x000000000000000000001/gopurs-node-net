package socketaddress

// Uses gopurs_runtime for boxed SocketAddress option records.
import "gopurs/output/gopurs_runtime"

type NetSocketAddress struct {
	Address      string
	Family       string
	Port         int64
	FlowLabel    int64
	HasFlowLabel bool
}

func NewImpl(opts any) *NetSocketAddress {
	m := gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value))
	sa := &NetSocketAddress{
		Address: "127.0.0.1",
		Family:  "ipv4",
	}
	if v, ok := m["family"]; ok {
		sa.Family = gopurs_runtime.Unbox[string](v)
		if sa.Family == "ipv6" {
			sa.Address = "::"
		}
	}
	if v, ok := m["address"]; ok {
		sa.Address = gopurs_runtime.Unbox[string](v)
	}
	if v, ok := m["port"]; ok {
		sa.Port = gopurs_runtime.Unbox[int64](v)
	}
	if v, ok := m["flowLabel"]; ok {
		sa.FlowLabel = gopurs_runtime.Unbox[int64](v)
		sa.HasFlowLabel = true
	}
	return sa
}

func Address(sa *NetSocketAddress) string {
	return sa.Address
}

func FamilyImpl(sa *NetSocketAddress) string {
	return sa.Family
}

func FlowLabelImpl(sa *NetSocketAddress) any {
	if !sa.HasFlowLabel {
		return nil
	}
	return sa.FlowLabel
}

func Port(sa *NetSocketAddress) int64 {
	return sa.Port
}
