# BatchCreateSubNetworkInterface

This API is used to batch create supplementary network interfaces.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/sub-network-interfaces/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --count
    required    integer    body    Number of batch created supplementary network interfaces
  --sub_network_interface.parent_id
    required    string    body    ID of the host network interface
    The value must be in standard UUID format.
    The value must be an existing port ID.
  --sub_network_interface.virsubnet_id
    required    string    body    ID of the virtual subnet.
    The value must be in standard UUID format.
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no supplementary network interface will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a supplementary network interface will be created.
  --sub_network_interface.allowed_address_pairs.[N].ip_address
    optional    string    body    IP address.
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  --sub_network_interface.allowed_address_pairs.[N].mac_address
    optional    string    body    MAC address
  --sub_network_interface.description
    optional    string    body    Provides supplementary information about the supplementary network interface.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --sub_network_interface.instance_id
    optional    string    body    ID of the instance to which the supplementary network interface belongs, for example, RDS instance ID.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  --sub_network_interface.instance_type
    optional    string    body    Type of the instance to which the supplementary network interface belongs, for example, RDS.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  --sub_network_interface.ipv6_enable
    optional    boolean    body    Whether to enable IPv6 for the supplementary network interface.
    The value can be true (enabled) or false (disabled).
    The default value is false.
  --sub_network_interface.project_id
    optional    string    body    ID of the project to which the supplementary network interface belongs.
    The value must be in standard UUID format.
    Only administrators have permission to specify project IDs.
  --sub_network_interface.security_groups.[N]
    optional    array<string>    body    Security group IDs, for example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
    The default value is the default security group.
  --sub_network_interface.tags.[N].key
    optional    string    body    Tag key.
    The key of the same resource must be unique.
  --sub_network_interface.tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC BatchCreateSubNetworkInterface/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchCreateSubNetworkInterface/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "count": 0,
    "dry_run": true,
    "sub_network_interface": {
      "allowed_address_pairs": [
        {
          "ip_address": "string",
          "mac_address": "string"
        }
      ],
      "description": "string",
      "instance_id": "string",
      "instance_type": "string",
      "ipv6_enable": true,
      "parent_id": "string",
      "project_id": "string",
      "security_groups": [
        {}
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "virsubnet_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC BatchCreateSubNetworkInterface/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "request_id": "344544c1-d053-4ad3-b673-900a0e01db7e",
  "sub_network_interfaces": [
    {
      "description": "",
      "id": "d1f8094c-bb3d-43c5-b625-52dd43eab451",
      "ipv6_ip_address": "2001:db8:a583:5d:11e8:b908:4fe6:9802",
      "mac_address": "fa:16:3e:97:1f:f5",
      "parent_device_id": "11185aa2-4e08-4d9e-87ed-84817280eaa7",
      "parent_id": "8b6c46f1-c68d-4bba-a922-2d97da185af5",
      "private_ip_address": "192.168.6.245",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 41,
      "vpc_id": null
    },
    {
      "description": "",
      "id": "0dce57ab-00de-443b-a7fe-e8ff68bd95bc",
      "ipv6_ip_address": "2001:db8:a583:5d:6c22:8ea2:c061:a802",
      "mac_address": "fa:16:3e:5a:61:84",
      "parent_device_id": "11185aa2-4e08-4d9e-87ed-84817280eaa7",
      "parent_id": "8b6c46f1-c68d-4bba-a922-2d97da185af5",
      "private_ip_address": "192.168.6.75",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 42,
      "vpc_id": null
    },
    {
      "description": "",
      "id": "1eca03ee-c0f1-4434-9c4c-87fe4426718c",
      "ipv6_ip_address": "2001:db8:a583:5d:2b45:a3ae:17db:ec02",
      "mac_address": "fa:16:3e:b8:ec:6d",
      "parent_device_id": "11185aa2-4e08-4d9e-87ed-84817280eaa7",
      "parent_id": "8b6c46f1-c68d-4bba-a922-2d97da185af5",
      "private_ip_address": "192.168.6.194",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 43,
      "vpc_id": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
