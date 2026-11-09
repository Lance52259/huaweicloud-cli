# AttachSubNetworkInterface

Attaching a Supplementary Network Interface

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/sub-network-interfaces/{{sub_network_interface_id}}/attach`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sub_network_interface_id
    required    string    path    **Definition**
    Supplementary network interface ID, which uniquely identifies the supplementary network interface.
    **Range**
    N/A
  --dry_run
    optional    boolean    body    **Definition**:
    Whether to only check the request.
    **Constraints**:
    N/A
    **Range**:
    - **true**: A check request will be sent and no supplementary network interface will be attached. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    - **false**: A request will be sent and a supplementary network interface will be attached.
    **Default Value**:
    **false**
  --sub_network_interface.parent_id
    optional    string    body    **Definition**:
    ID of the elastic network interface that a supplementary network interface is attached to.
    **Range**:
    The value is in UUID format with hyphens (-).
  --sub_network_interface.security_enabled
    optional    boolean    body    **Definition**:
    Whether the security option is enabled for a supplementary network interface. If the option is not enabled, the security group does not take effect.
    **Range**:
    N/A
  --sub_network_interface.security_groups.[N]
    optional    array<string>    body    **Definition**:
    IDs of the security groups that a supplementary network interface is associated with. For example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"].
    **Range**:
    If this parameter is not specified in the request, the supplementary network interface is automatically associated with the default security group after being attached.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC AttachSubNetworkInterface/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC AttachSubNetworkInterface/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "sub_network_interface": {
      "parent_id": "string",
      "security_enabled": true,
      "security_groups": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "sub_network_interface_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC AttachSubNetworkInterface/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**:
      Request ID.
    **Range**:
      N/A
  sub_network_interface.id
    string    **Definition**:
    ID of a supplementary network interface. After a supplementary network interface is created, a supplementary network interface ID is generated, which uniquely identifies the supplementary network interface.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interface.virsubnet_id
    string    **Definition**:
    ID of the virtual subnet that a supplementary network interface is located.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interface.private_ip_address
    string    **Definition**:
    Private IPv4 address of a supplementary network interface.
    **Range**:
    N/A
  sub_network_interface.ipv6_ip_address
    string    **Definition**:
    Private IPv6 address of a supplementary network interface.
    **Range**:
    N/A
  sub_network_interface.mac_address
    string    **Definition**:
    MAC address of a supplementary network interface.
    **Range**:
    The value is a valid MAC address assigned by the system randomly.
  sub_network_interface.parent_device_id
    string    **Definition**:
    Device ID of the host network interface that a supplementary network interface is attached to.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interface.parent_id
    string    **Definition**:
    ID of the elastic network interface that a supplementary network interface is attached to.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interface.description
    string    **Definition**:
    Description of a supplementary network interface.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  sub_network_interface.vpc_id
    string    **Definition**:
    ID of the VPC that a supplementary network interface belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  sub_network_interface.vlan_id
    integer    **Definition**:
    VLAN ID of a supplementary network interface.
    **Range**:
    1 to 4094
  sub_network_interface.security_groups.[N]
    array<string>    **Definition**:
    IDs of the security groups that a supplementary network interface is associated with. For example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"].
    **Range**:
    If this parameter is not specified in the request, the supplementary network interface is automatically associated with the default security group after being created.
  sub_network_interface.tags.[N].key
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
  sub_network_interface.tags.[N].value
    string    **Definition**:
    Tag value.
    **Range**:
      - Each value can contain a maximum of 255 Unicode characters and can be left blank.
      - The value can contain: 
    	 - Letters
        - Digits
        - Special characters: underscores (_), periods (.), colons (:), plus signs (+), hyphens (-), and equal signs (=)
        - Chinese characters
  sub_network_interface.project_id
    string    **Definition**:
    ID of the project that a supplementary network interface belongs to.
    **Range**:
    N/A
  sub_network_interface.created_at
    string    **Definition**
    Time when a supplementary network interface was created.
    **Range**
    N/A
  sub_network_interface.updated_at
    string    **Definition**
    Time when a supplementary network interface was updated.
    **Range**
    N/A
  sub_network_interface.allowed_address_pairs.[N].ip_address
    string    IP address.
    The value can be an IP address or CIDR block.
    You cannot set it to 0.0.0.0/0. Configure an independent security group for the port if parameter allowed_address_pairs has a CIDR block with a netmask length less than 24.
    If the value of parameter allowed_address_pairs is specified, parameter ip_address is mandatory.
  sub_network_interface.allowed_address_pairs.[N].mac_address
    string    MAC address
  sub_network_interface.state
    string    **Definition**:
    Status of a supplementary network interface.
    **Range**:
    - **NORMAL**: The supplementary network interface is attached to an elastic network interface.
    - **UNBOUND**: The supplementary network interface is not attached to an elastic network interface.
  sub_network_interface.instance_id
    string    **Definition**:
    ID of the cloud service instance that a supplementary network interface is attached to, for example, RDS instance ID.
    **Range**:
    N/A
  sub_network_interface.instance_type
    string    **Definition**:
    Type of the cloud service instance that a supplementary network interface is attached to, for example, RDS.
    **Range**:
    N/A
  sub_network_interface.scope
    string    **Definition**:
    Public network egress information of the site where a supplementary network interface works.
    **Range**:
    - **center**: default value, indicating the central AZ.
    - *AZ ID*: a specific AZ
  sub_network_interface.security_enabled
    boolean    **Definition**:
    Whether the security option is enabled for a supplementary network interface. If the option is not enabled, the security group does not take effect.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "f0893730b622bf32beea6fa5b387a5dc",
  "sub_network_interface": {
    "allowed_address_pairs": [],
    "created_at": "2025-02-10T08:17:16Z",
    "description": "",
    "id": "f8bb6b2a-6a63-4eca-bb40-d31173ae34ea",
    "instance_id": "",
    "instance_type": "",
    "ipv6_ip_address": "2407:c080:1200:2038:53a4:ad1c:ef34:f4ef",
    "mac_address": "fa:16:3e:26:7e:59",
    "parent_device_id": "285b2e45-2968-4f4c-8992-54e0d4c8da1d",
    "parent_id": "637748df-2986-4350-8303-95d259580fb3",
    "private_ip_address": "192.168.0.219",
    "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
    "scope": "center",
    "security_enabled": true,
    "security_groups": [
      "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
    ],
    "state": "NORMAL",
    "tags": [],
    "virsubnet_id": "08278e6c-61ca-46c1-9fc3-0d4f6c12f193",
    "vlan_id": 551,
    "vpc_id": "c10e1e02-9db2-4bd0-89ef-52536952627e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
