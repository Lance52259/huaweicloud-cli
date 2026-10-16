# ShowConnection

This API is used to query the details about a Layer 2 connection.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/instances/{{instance_id}}/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    - **Definition**: ID of a Layer 2 connection.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --instance_id
    required    string    path    - **Definition**: Unique ID of an enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

```bash
hcloud ESW ShowConnection --cli-profile=profileName --project_id=value --connection_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
  connection.fixed_ips.[N]
    array<string>    - **Definition**: Active and standby interface IP addresses used by the enterprise switch in the local Layer 2 subnet.
    - **Constraints**: The value is a string list. You can configure two strings in the standard IPv4 format. The IP address must be in the CIDR block of the Layer 2 subnet.
    - **Range**: N/A
    - **Default value**: N/A
  connection.id
    string    - **Definition**: ID of a Layer 2 connection.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connection.instance_id
    string    - **Definition**: Unique ID of the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connection.name
    string    - **Definition**: Layer 2 connection name.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  connection.project_id
    string    - **Definition**: ID of the project to which the enterprise switch belongs.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  connection.remote_infos.[N].segmentation_id
    integer    - **Definition**: The tunnel ID of the Layer 2 connection, also the VXLAN network identifier (VNI).
    - **Constraints**: The value must be the same as the VNI configured for the remote VXLAN.
    - **Range**: 1 to 16777216
    - **Default value**: N/A
  connection.remote_infos.[N].tunnel_ip
    string    - **Definition**: The remote tunnel IP address of the enterprise switch.
    - **Constraints**: The value cannot conflict with an existing subnet IP address.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
  connection.remote_infos.[N].tunnel_port
    integer    - **Definition**: The remote tunnel port of the Layer 2 connection.
    - **Constraints**: N/A
    - **Range**: 4789
    - **Default value**: N/A
  connection.remote_infos.[N].tunnel_type
    string    - **Definition**: The tunnel protocol type of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: **vxlan**
    - **Default value**: N/A
  connection.status
    string    - **Definition**: Status of the Layer 2 connection.
    - **Constraints**: N/A
    - **Range**:
        - **pending**: The Layer 2 connection is being created.
        - **connected**: The Layer 2 connection is connected.
        - **disconnect**: The Layer 2 connection is disconnected.
        - **failed**: Failed to create the Layer 2 connection.
        - **abnormal**: The Layer 2 connection is abnormal.
    - **Default value**: N/A
  connection.virsubnet_id
    string    - **Definition**: ID of the Layer 2 subnet associated with the Layer 2 connection.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connection.vpc_id
    string    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connection.created_at
    string    - **Definition**: Time when the Layer 2 connection was created.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  connection.updated_at
    string    - **Definition**: Time when the Layer 2 connection was updated.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection": {
    "created_at": "2025-06-24T06:09:03Z",
    "fixed_ips": [
      "192.168.1.170",
      "192.168.1.140"
    ],
    "id": "9cb4f6bd-89a0-4633-b53e-c333b8c9277f",
    "instance_id": "16b2eea7-5935-445d-8410-083b7064b939",
    "name": "l2conn-ba19",
    "project_id": "88104fcc62a640bfa0a0bf687607621c",
    "remote_infos": [
      {
        "segmentation_id": 6790,
        "tunnel_ip": "192.168.4.202",
        "tunnel_port": 4789,
        "tunnel_type": "vxlan"
      }
    ],
    "status": "abnormal",
    "updated_at": "2025-08-22T02:30:50Z",
    "virsubnet_id": "7ef08d1e-6e82-4133-9147-5dde6a50ee90",
    "vpc_id": "41829b5e-66c0-4928-a3d4-f4570ce81d8f"
  },
  "request_id": "7d685ccd5ce38dbd41d4ed4a7ef9cf19"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
