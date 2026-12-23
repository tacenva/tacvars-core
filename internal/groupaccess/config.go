package groupaccess

import (
	"fmt"
	"reflect"
	"strings"

	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type Config[A any, R any] struct {
	AccessModel   A
	ResourceModel R

	OwnerField  string
	OwnerColumn string
	OwnerLabel  string

	GroupField  string
	GroupColumn string

	ResourceIDField  string
	ResourceIDColumn string
}

type GroupCallbacks struct {
	PublicKeyOfGroups func(
		authorizer *tacenvaentity.User,
		groupIDs []string,
	) (map[string]string, error)

	AllAccessGroup func(
		sotID string,
	) ([]tacenvaentity.AccessGroup, error)

	SyncGroups func(
		sotID string,
		groups []tacenvaentity.AccessGroup,
		lastSyncChange *tacenvaentity.SyncChange,
	) error
}

func getStructValue(value any) (reflect.Value, error) {
	v := reflect.ValueOf(value)

	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return reflect.Value{}, fmt.Errorf("nil value")
		}

		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("expected struct")
	}

	return v, nil
}

func getStringField(value any, fieldName string) (string, error) {
	v, err := getStructValue(value)
	if err != nil {
		return "", err
	}

	field := v.FieldByName(fieldName)

	if !field.IsValid() {
		return "", fmt.Errorf("field %s not found", fieldName)
	}

	if field.Kind() != reflect.String {
		return "", fmt.Errorf("field %s is not a string", fieldName)
	}

	return field.String(), nil
}

func setStringField(
	value any,
	fieldName string,
	fieldValue string,
) error {
	v := reflect.ValueOf(value)

	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("expected non-nil pointer")
	}

	v = v.Elem()

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("expected struct")
	}

	field := v.FieldByName(fieldName)

	if !field.IsValid() {
		return fmt.Errorf("field %s not found", fieldName)
	}

	if !field.CanSet() || field.Kind() != reflect.String {
		return fmt.Errorf("field %s cannot be set as string", fieldName)
	}

	field.SetString(fieldValue)

	return nil
}

func setWrappedKey(value any, wrappedKey string) error {
	v := reflect.ValueOf(value)

	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("expected non-nil pointer")
	}

	v = v.Elem()

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("expected struct")
	}

	var target reflect.Value

	for i := 0; i < v.NumField(); i++ {
		fieldType := v.Type().Field(i)
		field := v.Field(i)

		if !strings.HasPrefix(fieldType.Name, "Wrapped") ||
			!strings.HasSuffix(fieldType.Name, "Key") {
			continue
		}

		if field.Kind() != reflect.String || !field.CanSet() {
			continue
		}

		if target.IsValid() {
			return fmt.Errorf(
				"multiple wrapped key fields found in %s",
				v.Type(),
			)
		}

		target = field
	}

	if !target.IsValid() {
		return fmt.Errorf(
			"wrapped key field not found in %s",
			v.Type(),
		)
	}

	target.SetString(wrappedKey)

	return nil
}

func normalizeIDs(ids []string, label string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	result := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))

	for _, id := range ids {
		id = strings.TrimSpace(id)

		if id == "" {
			return nil, fmt.Errorf("%s cannot be empty", label)
		}

		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		result = append(result, id)
	}

	return result, nil
}
