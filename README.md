# rancher-node-driver-ocp

Minimal Rancher node driver (Docker Machine) for OCP GraphQL.

## Usage

Build:

```bash
go build -o bin/docker-machine-driver-ocp
```

Run driver directly:

```bash
./bin/docker-machine-driver-ocp
```

## Flags

- `--ocp-endpoint` (env `OCP_ENDPOINT`): GraphQL endpoint URL
- `--ocp-auth-token` (env `OCP_AUTH_TOKEN`): API token
- `--ocp-project-id` (env `OCP_PROJECT_ID`): Project ID
- `--ocp-flavor-id` (env `OCP_FLAVOR_ID`): Flavor ID
- `--ocp-image-id` (env `OCP_IMAGE_ID`): Image ID
- `--ocp-network-id` (env `OCP_NETWORK_ID`): Network ID
- `--ocp-public-ip`: Allocate public IP
- `--ocp-user-data` (env `OCP_USER_DATA`): cloud-init data (raw or base64)
