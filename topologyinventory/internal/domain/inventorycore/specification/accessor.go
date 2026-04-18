package specification

import (
	"reflect"

	"topologyinventory/internal/domain/valueobject"
)

func fieldValue(candidate any, fieldName string) (reflect.Value, bool) {
	value := reflect.ValueOf(candidate)
	if !value.IsValid() {
		return reflect.Value{}, false
	}

	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Value{}, false
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return reflect.Value{}, false
	}

	field := value.FieldByName(fieldName)
	if !field.IsValid() {
		return reflect.Value{}, false
	}

	return field, true
}

func locationCountry(candidate any) (string, bool) {
	field, ok := fieldValue(candidate, "Location")
	if !ok {
		return "", false
	}

	location, ok := field.Interface().(valueobject.Location)
	if !ok {
		return "", false
	}

	return location.Country, true
}

func equipmentIP(candidate any) (valueobject.IP, bool) {
	field, ok := fieldValue(candidate, "IP")
	if !ok {
		return valueobject.IP{}, false
	}

	ip, ok := field.Interface().(valueobject.IP)
	if !ok {
		return valueobject.IP{}, false
	}

	return ip, true
}

func switchNetworksLen(candidate any) (int, bool) {
	field, ok := fieldValue(candidate, "SwitchNetworks")
	if !ok || field.Kind() != reflect.Slice {
		return 0, false
	}

	return field.Len(), true
}

func routersLen(candidate any) (int, bool) {
	field, ok := fieldValue(candidate, "Routers")
	if !ok || field.Kind() != reflect.Map {
		return 0, false
	}

	return field.Len(), true
}

func switchesLen(candidate any) (int, bool) {
	field, ok := fieldValue(candidate, "Switches")
	if !ok || field.Kind() != reflect.Map {
		return 0, false
	}

	return field.Len(), true
}

func routerType(candidate any) (valueobject.RouterType, bool) {
	field, ok := fieldValue(candidate, "RouterType")
	if !ok {
		return valueobject.RouterType(""), false
	}

	routerType, ok := field.Interface().(valueobject.RouterType)
	if !ok {
		return valueobject.RouterType(""), false
	}

	return routerType, true
}

func switchNetworks(candidate any) ([]valueobject.Network, bool) {
	field, ok := fieldValue(candidate, "SwitchNetworks")
	if !ok {
		return nil, false
	}

	networks, ok := field.Interface().([]valueobject.Network)
	if !ok {
		return nil, false
	}

	return networks, true
}
