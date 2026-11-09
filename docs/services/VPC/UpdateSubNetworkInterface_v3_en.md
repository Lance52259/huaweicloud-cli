# UpdateSubNetworkInterface

This API is used to update a supplementary network interface.

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/vpc/sub-network-interfaces/{{sub_network_interface_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sub_network_interface_id
    required    string    path    Supplementary network interface ID, which uniquely identifies the supplementary network interface.
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no supplementary network interface will be updated. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a supplementary network interface will be updated.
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
  --sub_network_interface.security_groups.[N]
    optional    array<string>    body    Security group IDs, for example, "security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC UpdateSubNetworkInterface/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC UpdateSubNetworkInterface/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "sub_network_interface": {
      "allowed_address_pairs": [
        {
          "ip_address": "string",
          "mac_address": "string"
        }
      ],
      "description": "string",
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
hcloud VPC UpdateSubNetworkInterface/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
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
  "request_id": "ceb6273e-1ec9-4168-ac11-3dfeaacfc889",
  "sub_network_interface": {
    "created_at": "2020-05-19T01:16:25",
    "description": null,
    "id": "2be868f2-f7c9-48db-abc0-eea0b9105b0d",
    "ipv6_ip_address": null,
    "mac_address": "fa:16:3e:48:f8:6f",
    "parent_device_id": "1ab01f1d-4ef7-4d83-82be-802b3aca0223",
    "parent_id": "637748df-2986-4350-8303-95d259580fb3",
    "private_ip_address": "10.0.0.225",
    "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
    "security_groups": [
      "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
    ],
    "tags": [],
    "virsubnet_id": "08278e6c-61ca-46c1-9fc3-0d4f6c12f193",
    "vlan_id": 2787,
    "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
