# ShowInstance

This API is used to query the details about an enterprise switch.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    - **Definition**: Unique ID of an enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

```bash
hcloud ESW ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance.id
    string    - **Definition**: Unique ID of the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instance.name
    string    - **Definition**: Name of the enterprise switch.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  instance.project_id
    string    - **Definition**: ID of the project to which the enterprise switch belongs.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instance.region
    string    - **Definition**: ID of the region where the enterprise switch is created.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instance.flavor_ref
    string    - **Definition**: Enterprise switch flavors.
    - **Constraints**: N/A
    - **Range**: For details, see the response of the flavor list API.
    - **Default value**: N/A
  instance.ha_mode
    string    - **Definition**: HA mode of the enterprise switch.
    - **Constraints**: Currently, only **ha** is supported.
    - **Range**: **ha**
    - **Default value**: N/A
  instance.status
    string    - **Definition**: Status of the enterprise switch.
    - **Constraints**: N/A
    - **Range**:
        - **active**: The enterprise switch is running.
        - **failed**: Failed to create the enterprise switch.
        - **abnormal**: The enterprise switch is abnormal.
        - **build**: The enterprise switch is being created.
        - **frozen**: The enterprise switch is frozen.
    - **Default value**: N/A
  instance.created_at
    string    - **Definition**: Time when the enterprise switch was created.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  instance.updated_at
    string    - **Definition**: Time when the enterprise switch was updated.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  instance.description
    string    - **Definition**: Description of the enterprise switch.
    - **Constraints**:
        - The value can contain 0 to 255 characters.
        - Angle brackets (<>) are not allowed.
    - **Range**: N/A
    - **Default value**: N/A
  instance.tunnel_info.vpc_id
    string    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instance.tunnel_info.virsubnet_id
    string    - **Definition**: ID of the tunnel subnet where the enterprise switch is located.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instance.tunnel_info.tunnel_ip
    string    - **Definition**: Local tunnel IP address of the enterprise switch.
    - **Constraints**: The value cannot conflict with an existing subnet IP address.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
  instance.tunnel_info.tunnel_port
    integer    - **Definition**: Tunnel port of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: 4789
    - **Default value**: N/A
  instance.tunnel_info.tunnel_type
    string    - **Definition**: The tunnel protocol type of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: **vxlan**
    - **Default value**: N/A
  instance.charge_infos.charge_mode
    string    - **Definition**: Billing mode.
    - **Constraints**: N/A
    - **Range**: **postPaid**, indicates the pay-per-use billing mode. 
    - **Default value**: N/A
  instance.availability_zones.primary
    string    - **Definition**: AZ where the default active node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  instance.availability_zones.standby
    string    - **Definition**: AZ where the default standby node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": {
    "availability_zones": {
      "primary": "cn-southwest-111a",
      "standby": "cn-southwest-111a"
    },
    "charge_infos": {
      "charge_mode": "postPaid"
    },
    "created_at": "2025-08-18T12:24:27Z",
    "description": "test",
    "flavor_ref": "l2cg.large.ha",
    "ha_mode": "ha",
    "id": "9620118d-048b-4de7-96f9-a81adb2e8bc3",
    "name": "esw",
    "project_id": "24908e6eda8547a4bee256c8a3b3e257",
    "region": "cn-southwest-248",
    "status": "active",
    "tunnel_info": {
      "tunnel_ip": "192.168.0.54",
      "tunnel_port": 4789,
      "tunnel_type": "vxlan",
      "virsubnet_id": "159c16da-e66f-462e-b2ba-106b9e940820",
      "vpc_id": "2bbf1a14-fb12-4c8d-8720-59bbce1160d8"
    },
    "updated_at": "2025-08-22T07:46:11Z"
  },
  "request_id": "90016460759578d6b92588b536a13c13"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
