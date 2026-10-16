# CreateRoceNetwork

This API is used to create a RoCE network in the system. It is used when you need to create a dedicated RoCE network for high-performance computing or low-latency applications. Before using this API, ensure that you have logged in to the system and have the permission to create a RoCE network, and the required network resources have been configured in the system. After the creation, a RoCE network is created, and details about the RoCE network are returned, including the network ID, subnet information, and configuration parameters. If you do not have the required permission, the system lacks necessary network resources, or the network configuration parameters are invalid, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/networks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --network_type
    optional    string    body    **Definition**: RoCE network type.
    **Constraints**: N/A
    **Range**:
    - **vxlan_roce**
    - **roce_v2**
    **Default Value**: N/A
  --physical_network
    optional    string    body    **Definition**: Physical network name.
    **Constraints**: ^[-_.a-zA-Z0-9]{1,64}$
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts CreateRoceNetwork --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  network.id
    string    **Definition**: RoCE network ID.
    **Range**: N/A
  network.name
    string    **Definition**: RoCE network name.
    **Range**: N/A
  network.project_id
    string    **Definition**: Project ID.
    **Range**: N/A
  network.status
    string    **Definition**: Status.
    **Definition**: N/A
  network.tenant_id
    string    **Definition**: Tenant ID.
    **Range**: N/A
  network.subnets
    string    **Definition**: Subnet.
    **Range**: N/A
  network.provider:network_type
    string    **Definition**: RoCE network type.
    **Range**: N/A
  network.provider:physical_network
    string    **Definition**: Physical network.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network": {
    "id": "11111cfe-7234-4105-8307-0f7eb8a0244c",
    "name": "lite server_roce_pod101_0b15",
    "project_id": "11111583c880d2362fd1c012d7bb14bf",
    "provider:network_type": "vxlan_roce",
    "provider:physical_network": "roce_pod101",
    "status": "ACTIVE",
    "subnets": "[\"11111d19-8a52-417e-9fef-aa88e68ac4a5\"]",
    "tenant_id": "11111583c880d2362fd1c012d7bb14bf"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
