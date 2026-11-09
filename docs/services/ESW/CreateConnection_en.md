# CreateConnection

This API is used to create a Layer 2 connection for an enterprise switch.

- Service: ESW (ESW)
- API Version: v3
- Request: `POST /v3/{{project_id}}/l2cg/instances/{{instance_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    - **Definition**: Unique ID of an enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --connection.name
    required    string    body    - **Definition**: Layer 2 connection name.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  --connection.remote_infos.[N].segmentation_id
    required    integer    body    - **Definition**: The tunnel ID of the Layer 2 connection, also the VXLAN network identifier (VNI).
    - **Constraints**: The value must be the same as the VNI configured for the remote VXLAN.
    - **Range**: 1 to 16777216
    - **Default value**: N/A
  --connection.remote_infos.[N].tunnel_ip
    required    string    body    - **Definition**: The remote tunnel IP address of the enterprise switch.
    - **Constraints**: The value must be the same as the VTEP IP address configured for the remote VXLAN.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
  --connection.virsubnet_id
    required    string    body    - **Definition**: ID of the Layer 2 subnet associated with the Layer 2 connection.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --connection.vpc_id
    required    string    body    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --connection.fixed_ips.[N]
    optional    array<string>    body    - **Definition**: Active and standby interface IP addresses used by the enterprise switch in the local Layer 2 subnet.
    - **Constraints**: The value is a string list. You can configure two strings in the standard IPv4 format. The IP address must be in the CIDR block of the Layer 2 subnet.
    - **Range**: N/A
    - **Default value**: N/A
  --connection.remote_infos.[N].tunnel_port
    optional    integer    body    - **Definition**: The remote tunnel port of the Layer 2 connection.
    - **Constraints**: N/A
    - **Range**: 4789
    - **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ESW CreateConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ESW CreateConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connection": {
      "fixed_ips": [
        {}
      ],
      "name": "lisiaa",
      "remote_infos": [
        {
          "segmentation_id": 10000,
          "tunnel_ip": "string",
          "tunnel_port": 0
        }
      ],
      "virsubnet_id": "67d2ed7f-f895-46df-a119-3378a2077efd",
      "vpc_id": "6b933ada-1ea9-4df9-9770-c94d0a646bf2"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ESW CreateConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "connection": {
    "created_at": "2025-07-28T08:39:59Z",
    "fixed_ips": [
      "192.168.0.11",
      "192.168.0.12"
    ],
    "id": "555fe9b7-62fe-48c6-a73d-a62413f110f1",
    "instance_id": "87fea8df-3e0d-473a-a1bd-e6a76157f4ce",
    "name": "l2conn-7a0c",
    "project_id": "dd9e484e058b48e18b820948dcbd480e",
    "remote_infos": [
      {
        "segmentation_id": 7127,
        "tunnel_ip": "192.168.111.111",
        "tunnel_port": 4789,
        "tunnel_type": "vxlan"
      }
    ],
    "status": "pending",
    "updated_at": "2025-07-28T08:39:59Z",
    "virsubnet_id": "2c649856-0d44-400c-8194-f6d67603e0eb",
    "vpc_id": "6ae030de-f630-476e-8284-7bcfbd94929d"
  },
  "request_id": "318ad7fa0bae74f2b0a22b44d6740309"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
