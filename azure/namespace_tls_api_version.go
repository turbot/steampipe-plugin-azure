package azure

import (
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
)

// namespaceTLSAPIVersion is the API version the Service Bus and Event Hubs namespace hydrates read
// minimumTlsVersion at. It is the newest stable version of both providers. From it on, the services
// report a namespace still set to 1.0 or 1.1 as 1.2, the floor they now enforce since retiring
// TLS 1.0 and 1.1; older versions return the stored 1.0 or 1.1. The Azure CLI and portal show the
// enforced value, so the tables do too. The SDK modules default to other versions (armeventhub
// v1.3.0: 2024-01-01; armservicebus/v2 v2.0.0-beta.5: 2026-07-01-preview), so it is pinned here.
const namespaceTLSAPIVersion = "2026-01-01"

// withAPIVersion returns a copy of the session's client options that requests the given API version.
func withAPIVersion(options *arm.ClientOptions, apiVersion string) *arm.ClientOptions {
	o := arm.ClientOptions{}
	if options != nil {
		o = *options
	}
	o.APIVersion = apiVersion
	return &o
}
