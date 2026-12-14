package gen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// UpdateCall is one helper call inside ApplySetUnset.
// Target is the request expression passed after the attribute key.
type UpdateCall struct {
	Helper string
	Target string
	// NoKey leaves the attribute key out of the call, for a function that takes the requests and decides itself.
	NoKey bool
}

// attachUpdateMappings records the update helper of each attribute, where the ALTER of the object writes it (see
// placeInAlter). An attribute that no group holds is sent with the main request.
func attachUpdateMappings(obj ssot.Object, pairs []attributePair) {
	objectName := obj.Name
	// A variant without an ALTER spec is updated with the ALTER of its base.
	obj = obj.AlterOwner()
	for _, pair := range pairs {
		src := pair.def
		// TODO (next PRs): Support nested attributes whose fields are updated one by one. A nested attribute is updated as one
		// value only when its mapping says so.
		if len(src.NestedFields()) > 0 && !ssot.UpdatesWholeValue(src.UpdateMapping) {
			continue
		}
		name := src.Name
		// The SET request constructor takes a required SET attribute.
		if slices.ContainsFunc(obj.RequiredSetAttributes(), func(attr *ssot.Attribute) bool { return attr.Name == name }) {
			continue
		}
		placement := placeInAlter(obj, name)
		// A custom update decides itself, so it can fill a SET attribute from a field of a nested block.
		_, custom := src.UpdateMapping.(ssot.CustomUpdateMapping)
		if !custom && !placement.updated() {
			if src.UpdateMapping != nil {
				panic(fmt.Sprintf("object %q: attribute %q has an UpdateMapping, but it is in neither the SET nor the UNSET block", objectName, name))
			}
			continue
		}
		call, ok := updateCallFor(objectName, src, placement.setOnly())
		if !ok {
			if placement.restricted && src.CanUpdate() {
				panic(fmt.Sprintf("object %q: attribute %q is in the SET or UNSET block, but no update helper can be deduced for it, so give it an UpdateMapping or SkipUpdate", objectName, name))
			}
			continue
		}
		// An object whose ALTER has no UNSET block passes the SET request only to a custom update.
		if call.Requests && obj.HasAlterSpec() && !obj.HasAlterUnsetBlock() {
			call.Unset = false
		}
		if call.Set && obj.HasAlterSpec() && !obj.HasAlterSetBlock() {
			panic(fmt.Sprintf("object %q: attribute %q is updated with SET, but the ALTER spec has no SET block", objectName, src.Name))
		}
		if call.Unset && obj.HasAlterSpec() && !obj.HasAlterUnsetBlock() {
			panic(fmt.Sprintf("object %q: attribute %q is updated with UNSET, but the ALTER spec has no UNSET block, so give it a set-only UpdateMapping or SkipUpdate", objectName, src.Name))
		}
		target := updateTarget(call, src, "set"+placement.setGroup, "unset"+placement.unsetGroup)
		pair.out.UpdateCall = &UpdateCall{Helper: call.Helper, Target: target, NoKey: call.Requests}
	}
}

// alterPlacement is where the ALTER of an object writes one attribute.
type alterPlacement struct {
	// restricted is set when the ALTER spec has a SET or an UNSET block. Only the attributes of those blocks are updated.
	// Without such a block, the ALTER is not described by the spec, and every attribute that has an update helper is.
	restricted bool
	inSet      bool
	inUnset    bool
	// setGroup and unsetGroup name the group that holds the attribute. Empty is the main group.
	setGroup   string
	unsetGroup string
}

// updated reports whether the ALTER may update the attribute.
func (p alterPlacement) updated() bool {
	return !p.restricted || p.inSet || p.inUnset
}

// setOnly reports an attribute that the ALTER can set and cannot unset.
func (p alterPlacement) setOnly() bool {
	return p.restricted && !p.inUnset
}

// placeInAlter is where the ALTER of the object writes the attribute with this name.
func placeInAlter(obj ssot.Object, name string) alterPlacement {
	setGroup, inSet := alterGroupOf(obj.AlterSetGroups(), name)
	unsetGroup, inUnset := alterGroupOf(obj.AlterUnsetGroups(), name)
	return alterPlacement{
		restricted: obj.HasAlterSetBlock() || obj.HasAlterUnsetBlock(),
		inSet:      inSet,
		inUnset:    inUnset,
		setGroup:   setGroup,
		unsetGroup: unsetGroup,
	}
}

// alterGroupOf is the group that holds the attribute, and whether one does.
func alterGroupOf(groups []ssot.AlterGroupSpec, name string) (string, bool) {
	for _, group := range groups {
		if slices.ContainsFunc(group.Attributes, func(member *ssot.Attribute) bool { return member != nil && member.Name == name }) {
			return group.Name, true
		}
	}
	return ssot.MainAlterGroup, false
}

// updateTarget is the arguments of the update helper after the attribute key: the setters of the requests that hold the
// attribute, then the mapper if the helper takes one. The setters are With methods, or request fields for a helper that
// takes pointers.
func updateTarget(call ssot.UpdateCall, attr ssot.Attribute, setRequest, unsetRequest string) string {
	goName := genhelpers.SnakeCaseToCamel(attr.Name)
	if call.Field != "" {
		goName = call.Field
	}
	if call.Requests {
		var requests []string
		if call.Set {
			requests = append(requests, setRequest)
		}
		if call.Unset {
			requests = append(requests, unsetRequest)
		}
		return strings.Join(requests, ", ")
	}
	setter := func(request string) string {
		if call.Fields {
			return "&" + request + "." + goName
		}
		return request + ".With" + goName
	}
	var args []string
	if call.Set {
		args = append(args, setter(setRequest))
	}
	if call.Unset {
		args = append(args, setter(unsetRequest))
	}
	if call.Mapper != "" {
		args = append(args, call.Mapper)
	}
	return strings.Join(args, ", ")
}

// updateCallFor uses an explicit UpdateMapping when one is set.
// Otherwise it picks the helper from the attribute type and the schema default the attribute rules already chose.
// ForceNew and CreateOnly attributes are create-only, so they are left out of set/unset.
// SkipCreate does not leave the attribute out of set/unset.
// SkipUpdate does.
// setOnly is true for an attribute that is in the SET block and not in the UNSET block.
func updateCallFor(objectName string, src ssot.Attribute, setOnly bool) (ssot.UpdateCall, bool) {
	if src.SkipUpdate {
		return ssot.UpdateCall{}, false
	}
	if src.UpdateMapping != nil {
		return src.UpdateMapping.UpdateCall(objectName, src), true
	}
	return src.DeducedUpdateCall(objectName, setOnly)
}
