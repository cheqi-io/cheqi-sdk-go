package models

type InvoiceValidationReport struct {
	Profile          string                   `json:"profile"`
	Valid            bool                     `json:"valid"`
	CompleteDocument bool                     `json:"completeDocument"`
	Issues           []InvoiceValidationIssue `json:"issues"`
}

type InvoiceValidationIssue struct {
	RuleID  string `json:"ruleId"`
	Path    string `json:"path"`
	Message string `json:"message"`
}
