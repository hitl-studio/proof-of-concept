package router

import (
	"fmt"
	"reflect"

	tea "charm.land/bubbletea/v2"
)

// assertPointerModel ensures that the router stores the same model instance as
// the dependency injection container. Storing a value model would copy it into
// the navigation stack, allowing its state to diverge from the scoped instance
// returned by subsequent container resolutions.
func assertPointerModel(model tea.Model) {
	value := reflect.ValueOf(model)
	if !value.IsValid() || value.Kind() != reflect.Pointer || value.IsNil() {
		panic(fmt.Sprintf(
			"router: model must be a non-nil pointer, got %T",
			model,
		))
	}
}

// assertSameModel ensures that Update preserves the model's identity. If an
// update returned another instance, the router would continue with that new
// state while the dependency injection container would still resolve the
// original scoped model. Screen replacement must instead be performed
// explicitly through navigation coordinators.
func assertSameModel(current, updated tea.Model) {
	if current != updated {
		panic(fmt.Sprintf(
			"router: model update must return the same instance, got %T and %T",
			current,
			updated,
		))
	}
}
