package azure

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

// costScopePatterns are the scope forms the cost tables document, from the Azure Cost
// Management "scope" parameter (https://learn.microsoft.com/en-gb/rest/api/cost-management/query/usage).
// A "{name}" is one path segment holding an id or a name; every other segment is a fixed word.
var costScopePatterns = []string{
	"/subscriptions/{subscriptionId}",
	"/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}/billingProfiles/{billingProfileId}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}/billingProfiles/{billingProfileId}/invoiceSections/{invoiceSectionId}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}/invoiceSections/{invoiceSectionId}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}/customers/{customerId}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}/departments/{departmentId}",
	"/providers/Microsoft.Billing/billingAccounts/{billingAccountId}/enrollmentAccounts/{enrollmentAccountId}",
	"/providers/Microsoft.Billing/departments/{departmentId}",
	"/providers/Microsoft.Billing/enrollmentAccounts/{enrollmentAccountId}",
	"/providers/Microsoft.Management/managementGroups/{managementGroupId}",
}

// costScopeSubscriptionID is the shape of a subscription id.
var costScopeSubscriptionID = regexp.MustCompile(`^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$`)

// costScopeNameChar reports whether r may appear in the id or name segment of a scope: a
// letter or digit, or one of "_ . - ( ) :" (billing account ids hold a colon and an
// underscore, resource group names a dot and brackets). A slash, "?", "#", "%", "@", a
// space or a control character is not one.
func costScopeNameChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_.-():", r)
}

// costScopeNameOK reports whether seg is a usable id or name segment: not empty, not "." or
// ".." (a dot segment would walk out of the scope), and made only of costScopeNameChar.
func costScopeNameOK(seg string) bool {
	if seg == "" || strings.Trim(seg, ".") == "" {
		return false
	}
	for _, r := range seg {
		if !costScopeNameChar(r) {
			return false
		}
	}
	return true
}

// validateCostScope returns nil when scope is one of the documented scope forms (one trailing
// slash is allowed, and the fixed words are not case sensitive, as in Azure), else an error
// naming the accepted forms. It checks the value's shape only; Azure still decides whether the
// scope exists and whether the caller may read it.
func validateCostScope(scope string) error {
	segs := strings.Split(strings.TrimSuffix(scope, "/"), "/")
	if segs[0] == "" { // a leading slash
		segs = segs[1:]
		for _, pattern := range costScopePatterns {
			if costScopeMatches(segs, strings.Split(strings.TrimPrefix(pattern, "/"), "/")) {
				return nil
			}
		}
	}
	return fmt.Errorf("invalid scope %q: the scope must be one of %s", scope, strings.Join(costScopePatterns, ", "))
}

// costScopeMatches reports whether segs fit pattern, segment by segment.
func costScopeMatches(segs, pattern []string) bool {
	if len(segs) != len(pattern) {
		return false
	}
	for i, p := range pattern {
		if !strings.HasPrefix(p, "{") {
			if !strings.EqualFold(segs[i], p) {
				return false
			}
			continue
		}
		if p == "{subscriptionId}" {
			if !costScopeSubscriptionID.MatchString(segs[i]) {
				return false
			}
			continue
		}
		if !costScopeNameOK(segs[i]) {
			return false
		}
	}
	return true
}

// costScopeQual returns the table's scope qual, or "" when the query gave none (the caller then
// defaults to the connection's subscription). A value outside the documented forms is refused
// here, before any session or request is made.
func costScopeQual(d *plugin.QueryData) (string, error) {
	scope := d.EqualsQualString("scope")
	if scope == "" {
		return "", nil
	}
	if err := validateCostScope(scope); err != nil {
		return "", err
	}
	return scope, nil
}
