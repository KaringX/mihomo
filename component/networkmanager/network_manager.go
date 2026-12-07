package networkmanager

import "sync"

//meta-improve

type (
	NetworkPathChangedCallback            = func(string)
	NetworkDefaultInterfaceUpdateCallback = func(interfaceName string, interfaceIndex int32, isExpensive bool, isConstrained bool)
)

type NetworkManager struct {
	mu                                     sync.Mutex
	nextID                                 uint64
	networkPathChangedCallbacks            map[uint64]NetworkPathChangedCallback
	networkDefaultInterfaceUpdateCallbacks map[uint64]NetworkDefaultInterfaceUpdateCallback
}

var DefaultNetworkManager NetworkManager

func (nm *NetworkManager) RegisterNetworkPathChanged(callback NetworkPathChangedCallback) func() {
	if callback == nil {
		return func() {}
	}
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if nm.networkPathChangedCallbacks == nil {
		nm.networkPathChangedCallbacks = make(map[uint64]NetworkPathChangedCallback)
	}
	nm.nextID++
	id := nm.nextID
	nm.networkPathChangedCallbacks[id] = callback
	return func() {
		nm.mu.Lock()
		delete(nm.networkPathChangedCallbacks, id)
		nm.mu.Unlock()
	}
}

func (nm *NetworkManager) RegisterNetworkDefaultInterfaceUpdate(callback NetworkDefaultInterfaceUpdateCallback) func() {
	if callback == nil {
		return func() {}
	}
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if nm.networkDefaultInterfaceUpdateCallbacks == nil {
		nm.networkDefaultInterfaceUpdateCallbacks = make(map[uint64]NetworkDefaultInterfaceUpdateCallback)
	}
	nm.nextID++
	id := nm.nextID
	nm.networkDefaultInterfaceUpdateCallbacks[id] = callback
	return func() {
		nm.mu.Lock()
		delete(nm.networkDefaultInterfaceUpdateCallbacks, id)
		nm.mu.Unlock()
	}
}

func (nm *NetworkManager) UnregisterAll() {
	nm.mu.Lock()
	nm.networkPathChangedCallbacks = nil
	nm.networkDefaultInterfaceUpdateCallbacks = nil
	nm.mu.Unlock()
}

func (nm *NetworkManager) NotifyNetworkPathChanged(newPath string) {
	nm.mu.Lock()
	callbacks := make([]NetworkPathChangedCallback, 0, len(nm.networkPathChangedCallbacks))
	for _, callback := range nm.networkPathChangedCallbacks {
		callbacks = append(callbacks, callback)
	}
	nm.mu.Unlock()
	for _, callback := range callbacks {
		callback(newPath)
	}
}

func (nm *NetworkManager) NotifyNetworkDefaultInterfaceUpdate(interfaceName string, interfaceIndex int32, isExpensive bool, isConstrained bool) {
	nm.mu.Lock()
	callbacks := make([]NetworkDefaultInterfaceUpdateCallback, 0, len(nm.networkDefaultInterfaceUpdateCallbacks))
	for _, callback := range nm.networkDefaultInterfaceUpdateCallbacks {
		callbacks = append(callbacks, callback)
	}
	nm.mu.Unlock()
	for _, callback := range callbacks {
		callback(interfaceName, interfaceIndex, isExpensive, isConstrained)
	}
}
