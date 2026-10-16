# MigrateSubNetworkInterface

This API is used to batch migrate supplementary network interfaces.

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/vpc/sub-network-interfaces/migrate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_info.parent_id
    required    string    body    ID of the destination host network interface
  --migration_info.sub_network_interfaces.[N].{*}
    required    string    body    -
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no supplementary network interface will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a supplementary network interface will be created.
```

## Examples

```bash
hcloud VPC MigrateSubNetworkInterface/v3 --cli-profile=profileName --project_id=value --migration_info.parent_id=value --migration_info.sub_network_interfaces.[N].{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  sub_network_interfaces.[N].id
    string    **Definition**:
    ID of a supplementary network interface. After a supplementary network interface is created, a supplementary network interface ID is generated, which uniquely identifies the supplementary network interface.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interfaces.[N].virsubnet_id
    string    **Definition**:
    ID of the virtual subnet that a supplementary network interface is located.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interfaces.[N].private_ip_address
    string    **Definition**:
    Private IPv4 address of a supplementary network interface.
    **Range**:
    N/A
  sub_network_interfaces.[N].ipv6_ip_address
    string    **Definition**:
    Private IPv6 address of a supplementary network interface.
    **Range**:
    N/A
  sub_network_interfaces.[N].mac_address
    string    **Definition**:
    MAC address of a supplementary network interface.
    **Range**:
    The value is a valid MAC address assigned by the system randomly.
  sub_network_interfaces.[N].parent_device_id
    string    **Definition**:
    Device ID of the host network interface that a supplementary network interface is attached to.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interfaces.[N].parent_id
    string    **Definition**:
    ID of the elastic network interface that a supplementary network interface is attached to.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interfaces.[N].description
    string    **Definition**:
    Description of a supplementary network interface.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  sub_network_interfaces.[N].vpc_id
    string    **Definition**:
    ID of the VPC that a supplementary network interface belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interfaces.[N].vlan_id
    integer    **Definition**:
    VLAN ID of a supplementary network interface.
    **Range**:
    1 to 4094
  sub_network_interfaces.[N].security_groups.[N]
    array<string>    **Definition**:
    IDs of the security groups that a supplementary network interface is associated with. For example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"].
    **Range**:
    If this parameter is not specified in the request, the supplementary network interface is automatically associated with the default security group after being created.
  sub_network_interfaces.[N].tags.[N].key
    string    **Definition**:
    Tag key.
    **Range**:
      - A tag key can contain a maximum of 128 Unicode characters and cannot be left blank.
      - Each tag key of a resource must be unique.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  sub_network_interfaces.[N].tags.[N].value
    string    **Definition**:
    Tag value.
    **Range**:
      - Each value can contain a maximum of 255 Unicode characters and can be left blank.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  sub_network_interfaces.[N].project_id
    string    **Definition**:
    ID of the project that a supplementary network interface belongs to.
    **Range**:
    N/A
  sub_network_interfaces.[N].created_at
    string    **Definition**
    Time when a supplementary network interface was created.
    **Range**
    N/A
  sub_network_interfaces.[N].updated_at
    string    **Definition**
    Time when a supplementary network interface was updated.
    **Range**
    N/A
  sub_network_interfaces.[N].allowed_address_pairs.[N].ip_address
    string    IP address.
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  sub_network_interfaces.[N].allowed_address_pairs.[N].mac_address
    string    MAC address
  sub_network_interfaces.[N].state
    string    **Definition**:
    Status of a supplementary network interface.
    **Range**:
    - **NORMAL**: The supplementary network interface is attached to an elastic network interface.
    - **UNBOUND**: The supplementary network interface is not attached to an elastic network interface.
  sub_network_interfaces.[N].instance_id
    string    **Definition**:
    ID of the cloud service instance that a supplementary network interface is attached to, for example, RDS instance ID.
    **Range**:
    N/A
  sub_network_interfaces.[N].instance_type
    string    **Definition**:
    Type of the cloud service instance that a supplementary network interface is attached to, for example, RDS.
    **Range**:
    N/A
  sub_network_interfaces.[N].scope
    string    **Definition**:
    Public network egress information of the site where a supplementary network interface works.
    **Range**:
    - **center**: default value, indicating the central AZ.
    - *AZ ID*: a specific AZ
  sub_network_interfaces.[N].security_enabled
    boolean    **Definition**:
    Whether the security option is enabled for a supplementary network interface. If the option is not enabled, the security group does not take effect.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "30efa5e6-51af-4779-b645-744afb9d5fb5",
  "sub_network_interfaces": [
    {
      "created_at": "2020-06-28T12:32:38Z",
      "description": "",
      "id": "03abf0c9-b1d8-45a6-8aa6-39a3e1e26178",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:8c:2e:01",
      "parent_device_id": "9af5f2e5-1765-4b86-b342-ece52e785c8b",
      "parent_id": "930b0ce2-c069-4ca3-af21-0da323df98c7",
      "private_ip_address": "192.168.6.60",
      "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
      "security_enabled": true,
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "state": null,
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 1392,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    },
    {
      "created_at": "2020-06-28T12:32:39Z",
      "description": "",
      "id": "df26ba8c-f9fc-4bd8-831b-292f18b2a0b7",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:e6:bb:53",
      "parent_device_id": "9af5f2e5-1765-4b86-b342-ece52e785c8b",
      "parent_id": "930b0ce2-c069-4ca3-af21-0da323df98c7",
      "private_ip_address": "192.168.6.226",
      "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
      "security_enabled": true,
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "state": null,
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 1102,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
