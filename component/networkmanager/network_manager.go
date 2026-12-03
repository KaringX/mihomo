package networkmanager

//meta-improve

type (
	NetworkPathChangedCallback            = func(string)
	NetworkDefaultInterfaceUpdateCallback = func(interfaceName string, interfaceIndex int32, isExpensive bool, isConstrained bool)
)

type NetworkManager struct {
	networkPathChangedCallbacks            []NetworkPathChangedCallback
	networkDefaultInterfaceUpdateCallbacks []NetworkDefaultInterfaceUpdateCallback
}

var DefaultNetworkManager NetworkManager

func (nm *NetworkManager) RegisterNetworkPathChanged(callback NetworkPathChangedCallback) {
	nm.networkPathChangedCallbacks = append(nm.networkPathChangedCallbacks, callback)
}

func (nm *NetworkManager) RegisterNetworkDefaultInterfaceUpdate(callback NetworkDefaultInterfaceUpdateCallback) {
	nm.networkDefaultInterfaceUpdateCallbacks = append(nm.networkDefaultInterfaceUpdateCallbacks, callback)
}

func (nm *NetworkManager) UnregisterAll() {
	nm.networkPathChangedCallbacks = nil
	nm.networkDefaultInterfaceUpdateCallbacks = nil
}
