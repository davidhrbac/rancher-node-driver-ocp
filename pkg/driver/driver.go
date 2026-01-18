package driver

import (
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"strings"

	"github.com/docker/machine/libmachine/drivers"
	"github.com/docker/machine/libmachine/mcnflag"
	"github.com/docker/machine/libmachine/state"
	"rancher-node-driver-ocp/pkg/ocp"
)

type Driver struct {
	drivers.BaseDriver

	Endpoint   string
	AuthToken  string
	ProjectID  string
	FlavorID   string
	ImageID    string
	NetworkID  string
	PublicIP   bool
	UserData   string
	InstanceID string
}

func NewDriver(driverName string) *Driver {
	return &Driver{BaseDriver: drivers.BaseDriver{StorePath: ".", MachineName: driverName}}
}

func (d *Driver) GetCreateFlags() []mcnflag.Flag {
	return []mcnflag.Flag{
		mcnflag.StringFlag{Name: "ocp-endpoint", Usage: "OCP GraphQL endpoint", EnvVar: "OCP_ENDPOINT"},
		mcnflag.StringFlag{Name: "ocp-auth-token", Usage: "OCP API auth token", EnvVar: "OCP_AUTH_TOKEN"},
		mcnflag.StringFlag{Name: "ocp-project-id", Usage: "OCP project ID", EnvVar: "OCP_PROJECT_ID"},
		mcnflag.StringFlag{Name: "ocp-flavor-id", Usage: "OCP flavor ID", EnvVar: "OCP_FLAVOR_ID"},
		mcnflag.StringFlag{Name: "ocp-image-id", Usage: "OCP image ID", EnvVar: "OCP_IMAGE_ID"},
		mcnflag.StringFlag{Name: "ocp-network-id", Usage: "OCP network ID", EnvVar: "OCP_NETWORK_ID"},
		mcnflag.BoolFlag{Name: "ocp-public-ip", Usage: "Allocate a public IP"},
		mcnflag.StringFlag{Name: "ocp-user-data", Usage: "Cloud-init user data (raw or base64)", EnvVar: "OCP_USER_DATA"},
	}
}

func (d *Driver) SetConfigFromFlags(flags drivers.DriverOptions) error {
	d.Endpoint = flags.String("ocp-endpoint")
	d.AuthToken = flags.String("ocp-auth-token")
	d.ProjectID = flags.String("ocp-project-id")
	d.FlavorID = flags.String("ocp-flavor-id")
	d.ImageID = flags.String("ocp-image-id")
	d.NetworkID = flags.String("ocp-network-id")
	d.PublicIP = flags.Bool("ocp-public-ip")
	d.UserData = flags.String("ocp-user-data")

	if d.Endpoint == "" || d.AuthToken == "" || d.ProjectID == "" || d.FlavorID == "" || d.ImageID == "" || d.NetworkID == "" {
		return fmt.Errorf("missing required OCP parameters")
	}

	if d.UserData != "" && !looksBase64(d.UserData) {
		d.UserData = base64.StdEncoding.EncodeToString([]byte(d.UserData))
	}

	return nil
}

func (d *Driver) PreCreateCheck() error {
	if d.Endpoint == "" || d.AuthToken == "" {
		return fmt.Errorf("missing endpoint or auth token")
	}

	return nil
}

func (d *Driver) Create() error {
	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	instanceID, err := client.CreateInstance(ocp.CreateInstanceInput{
		Name:      d.GetMachineName(),
		ProjectID: d.ProjectID,
		FlavorID:  d.FlavorID,
		ImageID:   d.ImageID,
		NetworkID: d.NetworkID,
		PublicIP:  d.PublicIP,
		UserData:  d.UserData,
	})
	if err != nil {
		return err
	}

	d.InstanceID = instanceID

	return nil
}

func (d *Driver) Remove() error {
	if d.InstanceID == "" {
		return nil
	}

	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	if err := client.DeleteInstance(d.InstanceID); err != nil {
		return err
	}

	return nil
}

func (d *Driver) GetState() (state.State, error) {
	if d.InstanceID == "" {
		return state.None, nil
	}

	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	status, err := client.GetInstanceState(d.InstanceID)
	if err != nil {
		return state.None, err
	}

	switch strings.ToLower(status) {
	case "running", "active":
		return state.Running, nil
	case "stopped", "powered_off", "shutdown":
		return state.Stopped, nil
	case "error", "failed":
		return state.Error, nil
	case "building", "provisioning", "starting":
		return state.Starting, nil
	case "deleting":
		return state.Stopping, nil
	default:
		return state.None, nil
	}
}

func (d *Driver) GetIP() (string, error) {
	if d.InstanceID == "" {
		return "", nil
	}

	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	ip, err := client.GetInstanceIP(d.InstanceID)
	if err != nil {
		return "", err
	}

	if net.ParseIP(ip) == nil {
		return "", fmt.Errorf("invalid IP returned: %s", ip)
	}

	return ip, nil
}

func (d *Driver) Start() error {
	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	return client.PowerOnInstance(d.InstanceID)
}

func (d *Driver) Stop() error {
	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	return client.PowerOffInstance(d.InstanceID)
}

func (d *Driver) Restart() error {
	client := ocp.NewClient(d.Endpoint, d.AuthToken)

	return client.RebootInstance(d.InstanceID)
}

func (d *Driver) Kill() error {
	return d.Stop()
}

func (d *Driver) DriverName() string {
	return d.BaseDriver.DriverName()
}

func (d *Driver) GetSSHHostname() (string, error) {
	return d.GetIP()
}

func (d *Driver) GetURL() (string, error) {
	return "", nil
}

func (d *Driver) GetSSHUsername() string {
	if d.BaseDriver.SSHUser != "" {
		return d.BaseDriver.SSHUser
	}

	return "root"
}

func (d *Driver) SetMachineName(name string) {
	d.BaseDriver.MachineName = name
}

func (d *Driver) GetSSHKeyPath() string {
	return d.BaseDriver.GetSSHKeyPath()
}

func (d *Driver) GetSSHPort() (int, error) {
	return 22, nil
}

func (d *Driver) GetSSHKey() (string, error) {
	return "", nil
}

func (d *Driver) SetConfigFromFile(_ string) error {
	return nil
}

func looksBase64(value string) bool {
	if value == "" {
		return false
	}

	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return false
	}

	return base64.StdEncoding.EncodeToString(decoded) == value
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
