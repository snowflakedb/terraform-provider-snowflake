package sdk

import "log"

func (r *CreateDataMovementPolicyRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

func (v *DataMovementPolicyDetails) ID() SchemaObjectIdentifier {
	return v.Id
}

// ParseDataMovementPolicyDescribed reads the property rows of DESCRIBE DATA MOVEMENT POLICY. A row is missing when its list
// is empty or the comment is unset. The rule names are not qualified.
func ParseDataMovementPolicyDescribed(rows []DataMovementPolicyProperty) (DataMovementPolicyDetails, error) {
	details := DataMovementPolicyDetails{
		EnforceRules: make([]string, 0),
		AlertRules:   make([]string, 0),
	}
	for _, row := range rows {
		switch row.Name {
		case "ENFORCE_RULES":
			details.EnforceRules = ParseCommaSeparatedStringArray(row.Value, false)
		case "ALERT_RULES":
			details.AlertRules = ParseCommaSeparatedStringArray(row.Value, false)
		case "COMMENT":
			details.Comment = row.Value
		default:
			log.Printf("[WARN] unrecognized data movement policy property: %s", row.Name)
		}
	}
	return details, nil
}
