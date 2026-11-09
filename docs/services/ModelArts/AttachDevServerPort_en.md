# AttachDevServerPort

This API is used to attach a NIC to a Lite Server.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/{{id}}/attach-ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: DevServer instance ID.
    **Constraints**: Mandatory.
    **Range**: 1 to 64 characters.
    **Default Value**: N/A.
  --efi_protocol
    optional    string    body    **Definition**: EFI protocol.
    **Constraints**: N/A.
    **Range**: 1 to 64 characters.
    **Default Value**: N/A.
  --enable_efi
    optional    boolean    body    **Definition**: Specifies whether to enable EFI.
    **Constraints**: N/A.
    **Range**:
    - **true**: EFI is enabled.
    - **false**: EFI is not enabled.
    
    **Default Value**: N/A.
  --ip_address
    optional    string    body    **Definition**: IP address of the port.
    **Constraint**: The value cannot be updated.
    **Range**: CIDR block.
    **Default Value**: N/A.
  --name
    optional    string    body    **Definition**: NIC name.
    **Constraints**: N/A.
    **Range**: The value can contain up to 255 characters. This parameter is left blank by default.
    **Default Value**: N/A.
  --network_id
    optional    string    body    **Definition**: Subnet ID of the port.
    **Constraints**: If the **port_id** parameter is not specified, you need to create a NIC for attachment. In this case, the **network_id** parameter is mandatory.
    **Range**: The value must be a string in UUID format.
    **Default Value**: N/A
  --port_id
    optional    string    body    **Definition**: NIC ID. If this parameter is specified, an existing NIC is attached. In this case, other parameters are not required.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
  --security_groups.[N]
    optional    array<string>    body    **Definition**: ID list of associated security groups.
    **Constraints**: A port supports a maximum of 100 security groups by default.
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts AttachDevServerPort --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts AttachDevServerPort --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "efi_protocol": "string",
    "enable_efi": true,
    "ip_address": "string",
    "name": "string",
    "network_id": "string",
    "port_id": "string",
    "security_groups": [
      {}
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts AttachDevServerPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  mac_addr
    string    **Definition**: MAC address of the port. The MAC address is assigned by the system.
  port_id
    string    **Definition**: NIC ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
  port_state
    string    **Definition**: Port status.
    **Range**:
    - **ACTIVE**: The port is active and can be used for communications.
    - **BUILD**: The port is being created or configured.
    - **DOWN**: The port is inactive and cannot be used for communications.
  virsubnet_id
    string    **Definition**: ID of the subnet where the port is located.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "mac_addr": "fa:16:3e:b1:a1:01",
  "port_id": "e461f141-75df-4fac-903c-0831b1079123",
  "port_state": "ACTIVE",
  "virsubnet_id": "2ef6878e-0cf8-479e-b15d-e8e5b64c9642"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
