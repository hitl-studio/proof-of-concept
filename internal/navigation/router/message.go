package router

import tea "charm.land/bubbletea/v2"

// MessageRoute marks a Bubble Tea message as addressed to a specific model in
// the navigation stack. DestinationID must match the RouteID returned by the
// intended DestinationModel.
//
// Messages that do not implement MessageRoute are delivered to the active
// model at the top of the stack. A routed message may instead be delivered to
// its destination anywhere in the stack, allowing an inactive model to
// process results produced by its asynchronous commands.
type MessageRoute interface {
	DestinationID() string
}

// DestinationModel is a Bubble Tea model that can receive routed messages
// while it is stored in the navigation stack. RouteID must remain stable for the
// model's lifetime and identify at most one destination in a stack.
//
// The interface defines message addressing only. Model construction,
// ownership, and lifecycle remain responsibilities of the application
// composition.
type DestinationModel interface {
	tea.Model
	RouteID() string
}
