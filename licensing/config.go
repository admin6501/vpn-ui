package licensing

import "os"

var managedEndpoint, managedPublicKey string

// ConfigurePanel loads the service configuration for this panel build.
func ConfigurePanel(tokenPath string) error {
	if managedEndpoint != "" {
		return Configure(managedEndpoint, managedPublicKey, tokenPath)
	}
	return Configure(os.Getenv("VPNUI_LICENSE_URL"), os.Getenv("VPNUI_LICENSE_PUBLIC_KEY"), tokenPath)
}
