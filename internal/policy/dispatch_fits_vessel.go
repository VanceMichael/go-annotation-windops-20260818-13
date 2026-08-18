package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateDispatchFitsVessel(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.dispatch_capacity"); err != nil {
		return Result{}, err
	}
	if ctx.Requested < 0 || ctx.Used < 0 || ctx.Capacity < 0 {
		return Result{}, fault.New(fault.CodeInvalid, "policy.dispatch_capacity", "capacity cannot be negative")
	}
	manifestTotal := int64(0)
	for index, value := range ctx.Values {
		if value < 0 {
			return Result{}, fault.New(fault.CodeInvalid, "policy.dispatch_capacity", "manifest quantity cannot be negative")
		}
		if index < len(ctx.Values)-1 {
			manifestTotal += value
		}
	}
	total := ctx.Used + ctx.Requested + manifestTotal
	if total > ctx.Capacity {
		result := deny("dispatch_over_capacity", "dispatch manifest exceeds vessel capacity")
		result.Quantity = total - ctx.Capacity
		return result, nil
	}
	result := allow("dispatch manifest fits vessel capacity")
	result.Quantity = ctx.Capacity - total
	return result, nil
}

var _ = time.Second
var _ = fault.CodeInvalid
