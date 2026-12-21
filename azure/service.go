package azure

import (
	"bytes"
	"context"
	"crypto"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	cloudPolicy "github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/go-autorest/autorest"
	"github.com/Azure/go-autorest/autorest/azure"
	"github.com/Azure/go-autorest/autorest/azure/auth"
	"github.com/Azure/go-autorest/autorest/azure/cli"
	"github.com/turbot/go-kit/types"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

// Session info
type SessionNew struct {
	Cred           azcore.TokenCredential
	SubscriptionID string
	TenantID       string
	ClientOptions  *policy.ClientOptions
}

type Session struct {
	Authorizer              autorest.Authorizer
	CloudEnvironment        string
	Expires                 *time.Time
	GraphEndpoint           string
	ResourceManagerEndpoint string
	StorageEndpointSuffix   string
	SubscriptionID          string
	TenantID                string
}

/*
	GetNewSessionUpdated creates an session configured from (~/.steampipe/config, environment variables and CLI) in the order:

1. Client secret
2. Client certificate
3. Username and password
4. Federated token (OIDC)
5. Managed identity
6. CLI

The session is kept in the connection cache, so every caller shares it: copy
ClientOptions before changing a field of it.
*/
func GetNewSessionUpdated(ctx context.Context, d *plugin.QueryData) (session *SessionNew, err error) {
	logger := plugin.Logger(ctx)

	cacheKey := "GetNewSessionUpdated"
	if cachedData, ok := d.ConnectionCache.Get(ctx, cacheKey); ok {
		return cachedData.(*SessionNew), nil
	}

	logger.Debug("Auth session not found in cache, creating new session")

	var tenantID, subscriptionID, clientID, clientSecret, certificatePath, certificatePassword, username, password, environment, federatedToken, federatedTokenFile string
	azureConfig := GetConfig(d.Connection)

	if azureConfig.Environment != nil {
		environment = *azureConfig.Environment
	} else {
		environment = os.Getenv("AZURE_ENVIRONMENT")
	}

	if azureConfig.TenantID != nil {
		tenantID = *azureConfig.TenantID
	} else {
		tenantID = os.Getenv(auth.TenantID)
	}

	if azureConfig.SubscriptionID != nil {
		subscriptionID = *azureConfig.SubscriptionID
	} else {
		subscriptionID = os.Getenv(auth.SubscriptionID)
	}

	if azureConfig.ClientID != nil {
		clientID = *azureConfig.ClientID
	} else {
		clientID = os.Getenv(auth.ClientID)
	}

	if azureConfig.ClientSecret != nil {
		clientSecret = *azureConfig.ClientSecret
	} else {
		clientSecret = os.Getenv(auth.ClientSecret)
	}

	if azureConfig.CertificatePath != nil {
		certificatePath = *azureConfig.CertificatePath
	} else {
		certificatePath = os.Getenv(auth.CertificatePath)
	}

	if azureConfig.CertificatePassword != nil {
		certificatePassword = *azureConfig.CertificatePassword
	} else {
		certificatePassword = os.Getenv(auth.CertificatePassword)
	}

	if azureConfig.Username != nil {
		username = *azureConfig.Username
	} else {
		username = os.Getenv(auth.Username)
	}

	if azureConfig.Password != nil {
		password = *azureConfig.Password
	} else {
		password = os.Getenv(auth.Password)
	}

	if azureConfig.FederatedToken != nil {
		federatedToken = *azureConfig.FederatedToken
	} else {
		federatedToken = os.Getenv(envFederatedToken)
	}

	if azureConfig.FederatedTokenFile != nil {
		federatedTokenFile = *azureConfig.FederatedTokenFile
	} else {
		federatedTokenFile = os.Getenv(envFederatedTokenFile)
	}

	//  It's important to note that Microsoft has since integrated these isolated German cloud regions into the global Azure cloud infrastructure. This means that Azure Germany Cloud services are now provided through the global Azure regions with the same high standards of security, privacy, and compliance.
	// - SDK issue reference: https://github.com/Azure/azure-sdk-for-go/issues/20293
	// - Azure announcement: https://learn.microsoft.com/en-us/previous-versions/azure/germany/germany-welcome
	var cred azcore.TokenCredential
	cloudConfiguration := cloudConfigurationFromName(environment)
	clientOptions := policy.ClientOptions{ClientOptions: cloudPolicy.ClientOptions{Cloud: cloudConfiguration}}
	// The credentials sign in at the cloud's login host, login.microsoftonline.com
	// only for Azure public.
	credentialOptions := cloudPolicy.ClientOptions{Cloud: cloudConfiguration}

	// Retry policy
	retryRules := getRetryRules(d.Connection)
	clientOptions.Retry = cloudPolicy.RetryOptions{
		MaxRetries: int32(*retryRules.MaxErrorRetryAttempts),
		RetryDelay: *retryRules.MinErrorRetryDelay,
	}

	if tenantID != "" && subscriptionID != "" && clientID != "" && clientSecret != "" { // Client secret authentication
		cred, err = azidentity.NewClientSecretCredential(
			tenantID,
			clientID,
			clientSecret,
			&azidentity.ClientSecretCredentialOptions{ClientOptions: credentialOptions},
		)
		if err != nil {
			logger.Error("GetNewSessionUpdated", "client_secret_credential_error", err)
			return nil, err
		}
	} else if tenantID != "" && subscriptionID != "" && clientID != "" && certificatePath != "" { // Client certificate authentication

		// Load certificate from given path
		loadFile, err := os.ReadFile(certificatePath)
		if err != nil {
			return nil, fmt.Errorf("error reading certificate from %s: %v", certificatePath, err)
		}

		certs, key, err := parseClientCertificate(loadFile, certificatePassword)
		if err != nil {
			return nil, fmt.Errorf("error parsing certificate from %s: %v", certificatePath, err)
		}

		cred, err = azidentity.NewClientCertificateCredential(
			tenantID,
			clientID,
			certs,
			key,
			&azidentity.ClientCertificateCredentialOptions{ClientOptions: credentialOptions},
		)
		if err != nil {
			logger.Error("GetNewSessionUpdated", "client_certificate_credential_error", err)
			return nil, err
		}
	} else if tenantID != "" && subscriptionID != "" && clientID != "" && username != "" && password != "" { // Username password authentication
		cred, err = azidentity.NewUsernamePasswordCredential(
			tenantID,
			clientID,
			username,
			password,
			//nolint:staticcheck // SA1019: the type is deprecated with the credential, which the plugin still offers
			&azidentity.UsernamePasswordCredentialOptions{ClientOptions: credentialOptions},
		)
		if err != nil {
			logger.Error("GetNewSessionUpdated", "username_password_credential_error", err)
			return nil, err
		}
	} else if tenantID != "" && subscriptionID != "" && clientID != "" && (federatedToken != "" || federatedTokenFile != "") { // OIDC federated identity authentication
		cred, err = newFederatedTokenCredential(tenantID, clientID, federatedToken, federatedTokenFile, credentialOptions)
		if err != nil {
			logger.Error("GetNewSessionUpdated", "federated_token_credential_error", err)
			return nil, err
		}
	} else if tenantID != "" && subscriptionID != "" && clientID != "" { // Managed identity authentication
		cred, err = azidentity.NewManagedIdentityCredential(
			&azidentity.ManagedIdentityCredentialOptions{
				ID: azidentity.ClientID(clientID),
			},
		)
		if err != nil {
			logger.Error("GetNewSessionUpdated", "managed_identity_credential_error", err)
			return nil, err
		}
	} else { // CLI Authentication
		cred, err = azidentity.NewAzureCLICredential(nil)
		if err != nil {
			logger.Error("GetNewSessionUpdated", "cli_credential_error", err)
			return nil, err
		}
		if subscriptionID == "" {
			subscriptionId, err := getSubscriptionIDFromCLINew()
			if err != nil {
				return nil, err
			}
			subscriptionID = subscriptionId
		}
	}
	sess := &SessionNew{
		Cred:           cred,
		SubscriptionID: subscriptionID,
		TenantID:       tenantID,
		ClientOptions:  &clientOptions,
	}

	if err := d.ConnectionCache.Set(ctx, cacheKey, sess); err != nil {
		logger.Warn("GetNewSessionUpdated", "cache_key", cacheKey, "error", err)
	}

	return sess, nil
}

// cloudConfigurationFromName returns the cloud of an Azure environment name,
// matched case-insensitively so the connection's AZURECHINACLOUD and
// go-autorest's AzureChinaCloud agree. Azure Germany was folded into the
// global cloud, so it, an empty name and any unknown name are Azure public.
func cloudConfigurationFromName(name string) cloud.Configuration {
	switch strings.ToUpper(name) {
	case "AZURECHINACLOUD":
		return cloud.AzureChina
	case "AZUREUSGOVERNMENTCLOUD":
		return cloud.AzureGovernment
	default:
		return cloud.AzurePublic
	}
}

// getSubscriptionIDFromCLINew executes Azure CLI to get the subscription ID.
func getSubscriptionIDFromCLINew() (string, error) {
	const azureCLIPath = "AzureCLIPath"

	azureCLIDefaultPathWindows := fmt.Sprintf("%s\\Microsoft SDKs\\Azure\\CLI2\\wbin; %s\\Microsoft SDKs\\Azure\\CLI2\\wbin", os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"))
	const azureCLIDefaultPath = "/bin:/sbin:/usr/bin:/usr/local/bin"

	var cliCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cliCmd = exec.Command(fmt.Sprintf("%s\\system32\\cmd.exe", os.Getenv("windir")))
		cliCmd.Env = os.Environ()
		cliCmd.Env = append(cliCmd.Env, fmt.Sprintf("PATH=%s;%s", os.Getenv(azureCLIPath), azureCLIDefaultPathWindows))
		cliCmd.Args = append(cliCmd.Args, "/c", "az")
	} else {
		cliCmd = exec.Command("az")
		cliCmd.Env = os.Environ()
		cliCmd.Env = append(cliCmd.Env, fmt.Sprintf("PATH=%s:%s", os.Getenv(azureCLIPath), azureCLIDefaultPath))
	}
	cliCmd.Args = append(cliCmd.Args, "account", "show", "-o", "json")

	var stderr bytes.Buffer
	cliCmd.Stderr = &stderr

	output, err := cliCmd.Output()
	if err != nil {
		return "", fmt.Errorf("invoking Azure CLI failed with the following error: %v", err)
	}

	var accountResponse struct {
		SubscriptionID string `json:"id"`
	}
	err = json.Unmarshal(output, &accountResponse)
	if err != nil {
		return "", fmt.Errorf("error parsing JSON output: %v", err)
	}

	return accountResponse.SubscriptionID, nil
}

type subscription struct {
	SubscriptionID string `json:"subscriptionID,omitempty"`
	TenantID       string `json:"tenantID,omitempty"`
}

// https://github.com/Azure/go-autorest/blob/3fb5326fea196cd5af02cf105ca246a0fba59021/autorest/azure/cli/token.go#L126
// NewAuthorizerFromCLIWithResource creates an Authorizer configured from Azure CLI 2.0 for local development scenarios.
func getSubscriptionFromCLI(resource string) (*subscription, error) {
	// This is the path that a developer can set to tell this class what the install path for Azure CLI is.
	const azureCLIPath = "AzureCLIPath"

	// The default install paths are used to find Azure CLI. This is for security, so that any path in the calling program's Path environment is not used to execute Azure CLI.
	azureCLIDefaultPathWindows := fmt.Sprintf("%s\\Microsoft SDKs\\Azure\\CLI2\\wbin; %s\\Microsoft SDKs\\Azure\\CLI2\\wbin", os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"))

	// Default path for non-Windows.
	const azureCLIDefaultPath = "/bin:/sbin:/usr/bin:/usr/local/bin"

	// Validate resource, since it gets sent as a command line argument to Azure CLI
	const invalidResourceErrorTemplate = "resource %s is not in expected format. Only alphanumeric characters, [dot], [colon], [hyphen], and [forward slash] are allowed"
	match, err := regexp.MatchString("^[0-9a-zA-Z-.:/]+$", resource)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, fmt.Errorf(invalidResourceErrorTemplate, resource)
	}

	// Execute Azure CLI to get token
	var cliCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cliCmd = exec.Command(fmt.Sprintf("%s\\system32\\cmd.exe", os.Getenv("windir")))
		cliCmd.Env = os.Environ()
		cliCmd.Env = append(cliCmd.Env, fmt.Sprintf("PATH=%s;%s", os.Getenv(azureCLIPath), azureCLIDefaultPathWindows))
		cliCmd.Args = append(cliCmd.Args, "/c", "az")
	} else {
		cliCmd = exec.Command("az")
		cliCmd.Env = os.Environ()
		cliCmd.Env = append(cliCmd.Env, fmt.Sprintf("PATH=%s:%s", os.Getenv(azureCLIPath), azureCLIDefaultPath))
	}
	cliCmd.Args = append(cliCmd.Args, "account", "get-access-token", "-o", "json", "--resource", resource)

	var stderr bytes.Buffer
	cliCmd.Stderr = &stderr

	output, err := cliCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("invoking Azure CLI failed with the following error: %v", err)
	}

	var tokenResponse map[string]interface{}
	err = json.Unmarshal(output, &tokenResponse)
	if err != nil {
		return nil, err
	}

	return &subscription{
		SubscriptionID: tokenResponse["subscription"].(string),
		TenantID:       tokenResponse["tenant"].(string),
	}, nil
}

// WillExpireIn returns true if the Token will expire after the passed time.Duration interval
// from now, false otherwise.
func WillExpireIn(t time.Time, d time.Duration) bool {
	return !t.After(time.Now().Add(d))
}

// azcoreTokenAuthorizer bridges azcore.TokenCredential to autorest.Authorizer,
// enabling OIDC credentials to be used with legacy SDK clients.
type azcoreTokenAuthorizer struct {
	cred  azcore.TokenCredential
	scope string
}

// WithAuthorization returns an autorest.PrepareDecorator that adds a bearer
// token from the azcore.TokenCredential to the request Authorization header.
func (a *azcoreTokenAuthorizer) WithAuthorization() autorest.PrepareDecorator {
	return func(p autorest.Preparer) autorest.Preparer {
		return autorest.PreparerFunc(func(r *http.Request) (*http.Request, error) {
			req, err := p.Prepare(r)
			if err != nil {
				return req, err
			}
			token, err := a.cred.GetToken(context.Background(), cloudPolicy.TokenRequestOptions{
				Scopes: []string{a.scope},
			})
			if err != nil {
				return req, err
			}
			return autorest.Prepare(req, autorest.WithBearerAuthorization(token.Token))
		})
	}
}

// newFederatedTokenCredential creates an azidentity.ClientAssertionCredential
// from either an inline federated token or a file containing the token, as
// configured by federated_token or federated_token_file respectively. The token
// is sent to Entra ID as the OAuth 2.0 client_assertion parameter, at the
// login host of the cloud in options.
func newFederatedTokenCredential(tenantID, clientID, token, tokenFile string, options cloudPolicy.ClientOptions) (azcore.TokenCredential, error) {
	return azidentity.NewClientAssertionCredential(
		tenantID,
		clientID,
		federatedTokenGetter(token, tokenFile),
		&azidentity.ClientAssertionCredentialOptions{ClientOptions: options},
	)
}

// federatedTokenGetter returns the assertion callback used by
// newFederatedTokenCredential. An inline token takes precedence over the file;
// the file is read on every call so a rotated token is picked up.
func federatedTokenGetter(token, tokenFile string) func(ctx context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		if token != "" {
			return token, nil
		}
		content, err := os.ReadFile(tokenFile)
		if err != nil {
			return "", fmt.Errorf("error reading federated token from %s: %v", tokenFile, err)
		}
		return string(content), nil
	}
}

// parseClientCertificate loads the certificate and private key from PEM or
// PKCS#12 data. The password only applies to PKCS#12 and is dropped for PEM,
// since azidentity.ParseCertificates skips PEM parsing whenever a password is
// passed.
func parseClientCertificate(data []byte, password string) ([]*x509.Certificate, crypto.PrivateKey, error) {
	var pw []byte
	if block, _ := pem.Decode(data); block == nil && password != "" {
		pw = []byte(password)
	}
	return azidentity.ParseCertificates(data, pw)
}

// OIDC authentication keys.
//
// settingFederatedToken and settingFederatedTokenFile are custom keys carried
// through auth.EnvironmentSettings.Values to getApplicableAuthorizationDetails.
// envFederatedToken and envFederatedTokenFile are the environment variables used
// when the connection config does not set the value. AZURE_FEDERATED_TOKEN_FILE is
// the name the Azure SDK uses (azidentity.WorkloadIdentityCredential); the SDK has
// no env var for an inline token, so AZURE_FEDERATED_TOKEN is plugin specific.
const (
	settingFederatedToken     = "FEDERATED_TOKEN"
	settingFederatedTokenFile = "FEDERATED_TOKEN_FILE"

	envFederatedToken     = "AZURE_FEDERATED_TOKEN"
	envFederatedTokenFile = "AZURE_FEDERATED_TOKEN_FILE"
)

func GetNewSession(ctx context.Context, d *plugin.QueryData, tokenAudience string) (session *Session, err error) {
	logger := plugin.Logger(ctx)

	cacheKey := "GetNewSession" + tokenAudience
	if cachedData, ok := d.ConnectionCache.Get(ctx, cacheKey); ok {
		session = cachedData.(*Session)
		if session.Expires != nil && WillExpireIn(*session.Expires, 0) {
			logger.Trace("GetNewSession", "cache expired", "delete cache and obtain new session token")
			d.ConnectionCache.Delete(ctx, cacheKey)
		} else {
			return cachedData.(*Session), nil
		}
	}

	logger.Debug("Auth session not found in cache, creating new session")

	var subscriptionID, tenantID string
	settings := auth.EnvironmentSettings{
		Values:      map[string]string{},
		Environment: azure.PublicCloud, // Set public cloud as default
	}

	azureConfig := GetConfig(d.Connection)

	if azureConfig.TenantID != nil {
		tenantID = *azureConfig.TenantID
		settings.Values[auth.TenantID] = *azureConfig.TenantID
	} else {
		tenantID = os.Getenv(auth.TenantID)
		settings.Values[auth.TenantID] = os.Getenv(auth.TenantID)
	}

	if azureConfig.SubscriptionID != nil {
		subscriptionID = *azureConfig.SubscriptionID
		settings.Values[auth.SubscriptionID] = *azureConfig.SubscriptionID
	} else {
		subscriptionID = os.Getenv(auth.SubscriptionID)
		settings.Values[auth.SubscriptionID] = os.Getenv(auth.SubscriptionID)
	}

	if azureConfig.ClientID != nil {
		settings.Values[auth.ClientID] = *azureConfig.ClientID
	} else {
		settings.Values[auth.ClientID] = os.Getenv(auth.ClientID)
	}

	if azureConfig.ClientSecret != nil {
		settings.Values[auth.ClientSecret] = *azureConfig.ClientSecret
	} else {
		settings.Values[auth.ClientSecret] = os.Getenv(auth.ClientSecret)
	}

	if azureConfig.CertificatePath != nil {
		settings.Values[auth.CertificatePath] = *azureConfig.CertificatePath
	} else {
		settings.Values[auth.CertificatePath] = os.Getenv(auth.CertificatePath)
	}

	if azureConfig.CertificatePassword != nil {
		settings.Values[auth.CertificatePassword] = *azureConfig.CertificatePassword
	} else {
		settings.Values[auth.CertificatePassword] = os.Getenv(auth.CertificatePassword)
	}

	if azureConfig.Username != nil {
		settings.Values[auth.Username] = *azureConfig.Username
	} else {
		settings.Values[auth.Username] = os.Getenv(auth.Username)
	}

	if azureConfig.Password != nil {
		settings.Values[auth.Password] = *azureConfig.Password
	} else {
		settings.Values[auth.Password] = os.Getenv(auth.Password)
	}

	// OIDC configuration
	if azureConfig.FederatedToken != nil {
		settings.Values[settingFederatedToken] = *azureConfig.FederatedToken
	} else {
		settings.Values[settingFederatedToken] = os.Getenv(envFederatedToken)
	}

	if azureConfig.FederatedTokenFile != nil {
		settings.Values[settingFederatedTokenFile] = *azureConfig.FederatedTokenFile
	} else {
		settings.Values[settingFederatedTokenFile] = os.Getenv(envFederatedTokenFile)
	}

	if azureConfig.Environment != nil {
		env, err := azure.EnvironmentFromName(*azureConfig.Environment)
		if err != nil {
			logger.Error("GetNewSession", "Error getting environment from name with config environment", err)
			return nil, err
		}
		settings.Environment = env
		settings.Values[auth.EnvironmentName] = *azureConfig.Environment
	} else {
		env := azure.PublicCloud
		envName, ok := os.LookupEnv(auth.EnvironmentName)
		if ok {
			env, err = azure.EnvironmentFromName(envName)
			if err != nil {
				logger.Error("GetNewSession", "Error getting environment from name with no config environment", err)
				return nil, err
			}
			settings.Values[auth.EnvironmentName] = envName
		}
		settings.Environment = env
	}

	authMethod, resource, err := getApplicableAuthorizationDetails(ctx, settings, tokenAudience)
	if err != nil {
		logger.Error("GetNewSession", "getApplicableAuthorizationDetails error", err)
		return nil, err
	}
	settings.Values[auth.Resource] = resource

	var authorizer autorest.Authorizer
	var expiresOn *time.Time

	// so if it was not in cache - create session
	switch authMethod {
	case "Environment":
		logger.Trace("Creating new session authorizer from environment")
		authorizer, err = settings.GetAuthorizer()
		if err != nil {
			logger.Error("GetNewSession", "NewAuthorizerFromEnvironmentWithResource error", err)
			return nil, err
		}

	// Get the subscription ID and tenant ID for "GRAPH" token audience
	case "CLI":
		logger.Trace("Getting token for authorizer from Azure CLI")
		token, err := cli.GetTokenFromCLI(resource)
		if err != nil {
			logger.Error("GetNewSession", "get_token_from_cli_error", err)
			return nil, err
		}

		adalToken, err := token.ToADALToken()
		expiresOn = types.Time(adalToken.Expires())
		logger.Trace("GetNewSession", "Getting token for authorizer from Azure CLI, expiresOn", expiresOn.Local())

		if err != nil {
			logger.Error("GetNewSession", "Get token from Azure CLI error", err)
			// Check if the password was changed and the session token is stored in the system, or if the CLI is outdated
			if strings.Contains(err.Error(), "invalid_grant") {
				return nil, fmt.Errorf("ValidationError: The credential data used by the CLI has expired because you might have changed or reset the password. Please clear your browser's cookies and run 'az login'")
			}
			return nil, err
		}
		authorizer = autorest.NewBearerAuthorizer(&adalToken)

	case "OIDC":
		logger.Trace("Creating authorizer from OIDC federated token credential")
		tenantID := settings.Values[auth.TenantID]
		clientID := settings.Values[auth.ClientID]
		federatedToken := settings.Values[settingFederatedToken]
		federatedTokenFile := settings.Values[settingFederatedTokenFile]

		cred, err := newFederatedTokenCredential(tenantID, clientID, federatedToken, federatedTokenFile,
			cloudPolicy.ClientOptions{Cloud: cloudConfigurationFromName(settings.Environment.Name)})
		if err != nil {
			logger.Error("GetNewSession", "oidc_credential_error", err)
			return nil, err
		}

		scope := resource + "/.default"
		authorizer = &azcoreTokenAuthorizer{cred: cred, scope: scope}

	default:
		return nil, fmt.Errorf("invalid Azure authentication method: %s", authMethod)
	}

	// Get the subscription ID and tenant ID from CLI if not set in connection
	// config or environment variables
	if authMethod == "CLI" && (settings.Values[auth.SubscriptionID] == "" || settings.Values[auth.TenantID] == "") {
		logger.Trace("Getting subscription ID and/or tenant ID from from Azure CLI")
		subscription, err := getSubscriptionFromCLI(resource)
		if err != nil {
			logger.Error("GetNewSession", "getSubscriptionFromCLI error", err)
			return nil, err
		}
		tenantID = subscription.TenantID

		// Subscription ID set in config file or environment variable takes
		// precedence over the subscription ID set in the CLI
		if subscriptionID == "" {
			subscriptionID = subscription.SubscriptionID
			logger.Trace("Setting subscription ID from Azure CLI", "subscription_id", subscriptionID)
		}
	}

	sess := &Session{
		Authorizer:              authorizer,
		CloudEnvironment:        settings.Environment.Name,
		Expires:                 expiresOn,
		GraphEndpoint:           settings.Environment.GraphEndpoint,
		ResourceManagerEndpoint: settings.Environment.ResourceManagerEndpoint,
		StorageEndpointSuffix:   settings.Environment.StorageEndpointSuffix,
		SubscriptionID:          subscriptionID,
		TenantID:                tenantID,
	}

	var expireMins time.Duration
	if expiresOn != nil {
		expireMins = time.Until(*sess.Expires)
	} else {
		// Cache for 55 minutes to avoid expiry issue
		expireMins = time.Minute * 55
	}

	logger.Debug("Session saved in cache", "expiration_time", expireMins)
	if err := d.ConnectionCache.SetWithTTL(ctx, cacheKey, sess, expireMins); err != nil {
		logger.Warn("GetNewSession", "cache_key", cacheKey, "error", err)
	}

	return sess, err
}

func getApplicableAuthorizationDetails(ctx context.Context, settings auth.EnvironmentSettings, tokenAudience string) (authMethod string, resource string, err error) {
	logger := plugin.Logger(ctx)
	subscriptionID := settings.Values[auth.SubscriptionID]
	tenantID := settings.Values[auth.TenantID]
	clientID := settings.Values[auth.ClientID]
	// Azure environment name
	environmentName := settings.Values[auth.EnvironmentName]

	// OIDC fields
	federatedToken := settings.Values[settingFederatedToken]
	federatedTokenFile := settings.Values[settingFederatedTokenFile]

	// OIDC is picked only when no other explicit credential is set
	explicitCredential := settings.Values[auth.ClientSecret] != "" ||
		settings.Values[auth.CertificatePath] != "" ||
		(settings.Values[auth.Username] != "" && settings.Values[auth.Password] != "")

	if subscriptionID != "" && tenantID != "" && clientID != "" && (federatedToken != "" || federatedTokenFile != "") && !explicitCredential {
		authMethod = "OIDC"
	} else if subscriptionID == "" || (subscriptionID == "" && tenantID == "") {
		// CLI is the default authentication method
		authMethod = "CLI"
	} else if subscriptionID != "" && tenantID != "" && clientID != "" {
		// Works for client secret credentials, client certificate credentials, resource owner password, and managed identities
		authMethod = "Environment"
	} else {
		authMethod = "CLI"
	}

	logger.Debug("getApplicableAuthorizationDetails", "auth_method", authMethod)

	var environment azure.Environment
	// Get the environment endpoint to be used for authorization
	if environmentName == "" {
		settings.Environment = azure.PublicCloud
	} else {
		environment, err = azure.EnvironmentFromName(environmentName)
		if err != nil {
			logger.Error("getApplicableAuthorizationDetails", "get_environment_name_error", err)
			return
		}
		settings.Environment = environment
	}

	logger.Debug("getApplicableAuthorizationDetails", "token_audience", tokenAudience)

	switch tokenAudience {
	case "GRAPH":
		resource = settings.Environment.GraphEndpoint
	case "VAULT":
		resource = strings.TrimSuffix(settings.Environment.KeyVaultEndpoint, "/")
	case "MANAGEMENT":
		resource = settings.Environment.ResourceManagerEndpoint
	default:
		resource = settings.Environment.ResourceManagerEndpoint
	}

	logger.Debug("getApplicableAuthorizationDetails", "resource", resource)

	return
}

//// Retry config

type RetryRule struct {
	MaxErrorRetryAttempts *int
	MinErrorRetryDelay    *time.Duration
}

// Customize the RetryRules to implement custom retry rules
func getRetryRules(connection *plugin.Connection) *RetryRule {
	connectionConfig := GetConfig(connection)

	if connectionConfig.MaxErrorRetryAttempts != nil && *connectionConfig.MaxErrorRetryAttempts < 1 {
		panic("connection config has invalid value for \"max_error_retry_attempts\", it must be greater than or equal to 1")
	}

	if connectionConfig.MinErrorRetryDelay != nil && *connectionConfig.MinErrorRetryDelay < 1 {
		panic("connection config has invalid value for \"min_error_retry_delay\", it must be greater than or equal to 1")
	}

	// Fallback to the default value set by the go-autorest SDK.
	// Reference: https://github.com/Azure/go-autorest/blob/main/autorest/client.go#L42
	// In the newer **Azure SDK for Go**, the default value is 4 seconds.
	// Reference: https://github.com/Azure/azure-sdk-for-go/blob/main/sdk/azcore/policy/policy.go#L106
	maxRetries := 3
	minDelay := 30 * time.Second

	if connectionConfig.MaxErrorRetryAttempts != nil {
		maxRetries = int(*connectionConfig.MaxErrorRetryAttempts)
	}

	if connectionConfig.MinErrorRetryDelay != nil {
		minDelay = time.Duration(*connectionConfig.MinErrorRetryDelay) * time.Second
	}

	return &RetryRule{
		MaxErrorRetryAttempts: &maxRetries,
		MinErrorRetryDelay:    &minDelay,
	}
}

// ApplyRetryRules applies retry settings to any older Azure SDK client
func ApplyRetryRules(ctx context.Context, client interface{}, connection *plugin.Connection) {
	v := reflect.ValueOf(client).Elem()

	retryRules := getRetryRules(connection)

	// Set RetryAttempts if the field exists
	if field := v.FieldByName("RetryAttempts"); field.IsValid() && field.CanSet() {
		retryAttempts := int64(*retryRules.MaxErrorRetryAttempts)
		field.SetInt(retryAttempts)
	} else if field := v.FieldByName("RetryAttempts"); !field.IsValid() || !field.CanSet() {
		plugin.Logger(ctx).Warn("'RetryAttempts' could not be set")
	}

	// Set RetryDuration if the field exists
	if field := v.FieldByName("RetryDuration"); field.IsValid() && field.CanSet() {
		field.SetInt(int64(*retryRules.MinErrorRetryDelay))
	} else if field := v.FieldByName("RetryDuration"); !field.IsValid() || !field.CanSet() {
		plugin.Logger(ctx).Warn("'RetryDuration' could not be set")
	}
}
