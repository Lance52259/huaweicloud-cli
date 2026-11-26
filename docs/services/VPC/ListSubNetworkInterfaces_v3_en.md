# ListSubNetworkInterfaces

This API is used to query all supplementary network interfaces of a tenant. A maximum of 2000 records can be returned for each query.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/sub-network-interfaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    Provides supplementary information about the supplementary network interface. Multiple descriptions can be specified for filtering.
    This field can be used to filter supplementary network interfaces.
  --enable_eip
    optional    boolean    query    **Definition**
    Whether to filter a supplementary network interface with an EIP bound. You can use this field to filter supplementary network interfaces. Only one value can be specified for filtering.
    **Range**
    - **true**: Supplementary network interfaces with EIPs are filtered.
    - **false**: Supplementary network interfaces without EIPs are filtered.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    ID of the enterprise project that a supplementary network interface belongs to. This parameter is used to filter supplementary network interfaces by enterprise project.
    **Range**
    - The value is **0** or a string that contains a maximum of 36 bytes in UUID format with hyphens (-). **0** indicates the default enterprise project.
    - To obtain the supplementary network interfaces associated with all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --id
    optional    array<string>    query    ID of the supplementary network interface. Multiple IDs can be specified for filtering.
    This field can be used to filter out multiple supplementary network interfaces.
  --instance_id
    optional    array<string>    query    **Definition**
    ID of the cloud service instance that a supplementary network interface is attached to, for example, RDS instance ID. You can use this field to filter supplementary network interfaces. Multiple IDs can be specified for filtering.
    **Range**
    N/A
    **Constraints**
    N/A
    **Default Value**
    N/A
  --instance_type
    optional    array<string>    query    **Definition**
    Type of the cloud service instance that a supplementary network interface is attached to, for example, RDS. You can use this field to filter supplementary network interfaces. Multiple instance types can be specified for filtering.
    **Range**
    N/A
    **Constraints**
    N/A
    **Default Value**
    N/A
  --ipv6_ip_address
    optional    array<string>    query    **Definition**
    IPv6 address of a supplementary network interface. You can use this field to filter supplementary network interfaces. Multiple IP addresses can be specified for filtering.
    **Range**
    N/A
    **Constraints**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --mac_address
    optional    array<string>    query    MAC address of the supplementary network interface. Multiple MAC addresses can be specified for filtering.
    This field can be used to precisely filter supplementary network interfaces.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --parent_device_id
    optional    array<string>    query    **Definition**
    Device ID of the host network interface that a supplementary network interface is attached to. You can use this field to filter supplementary network interfaces. Multiple IDs can be specified for filtering.
    **Range**
    N/A
    **Constraints**
    N/A
    **Default Value**
    N/A
  --parent_id
    optional    array<string>    query    ID of the host network interface to which the supplementary network interface belongs. Multiple IDs can be specified for filtering.
    This field can be used to filter supplementary network interfaces of one or multiple host network interfaces.
  --private_ip_address
    optional    array<string>    query    Private IPv4 address of the supplementary network interface. Multiple IP addresses can be specified for filtering.
    This field can be used to filter out one or multiple supplementary network interfaces.
  --scope
    optional    string    query    **Definition**
    Public network egress information of the site where a supplementary network interface works. You can use this field to filter supplementary network interfaces.
    **Range**
    N/A
    **Constraints**
    N/A
    **Default Value**
    N/A
  --security_groups
    optional    array<string>    query    **Definition**
    ID of the security group that a supplementary network interface is associated with. You can use this field to filter supplementary network interfaces. Multiple IDs can be specified for filtering. [For details about how to obtain the security group ID, see [Querying Security Groups](vpc_apiv3_0011.xml).](tag:hws,hws_hk,hws_test)
    **Range**
    N/A
    **Constraints**
    N/A
    **Default Value**
    N/A
  --state
    optional    array<string>    query    **Definition**
    Status of a supplementary network interface. You can use this field to filter supplementary network interfaces. Multiple statuses can be specified for filtering.
    **Range**
    **NORMAL**: Supplementary network interfaces that have been attached to elastic network interfaces will be filtered.
    **UNBOUND**: Supplementary network interfaces that have not been attached to elastic network interfaces will be filtered.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --virsubnet_id
    optional    array<string>    query    ID of the virtual subnet to which the supplementary network interface belongs. Multiple IDs can be specified for filtering.
    This field can be used to filter out supplementary network interfaces in one or multiple virtual subnets.
  --vlan_id
    optional    array<integer>    query    **Definition**
    VLAN ID of a supplementary network interface. You can use this field to filter supplementary network interfaces. Multiple VLAN IDs can be specified for filtering.
    **Range**
    1 to 4094
    **Constraints**
    N/A
    **Default Value**
    N/A
  --vpc_id
    optional    array<string>    query    ID of the VPC to which the supplementary network interface belongs. Multiple IDs can be specified for filtering.
    This field can be used to filter out supplementary network interfaces in one or multiple VPCs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSubNetworkInterfaces/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSubNetworkInterfaces/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enable_eip": true,
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "instance_id": [
      "value1"
    ],
    "instance_type": [
      "value1"
    ],
    "ipv6_ip_address": [
      "value1"
    ],
    "limit": 1,
    "mac_address": [
      "value1"
    ],
    "marker": "value",
    "parent_device_id": [
      "value1"
    ],
    "parent_id": [
      "value1"
    ],
    "private_ip_address": [
      "value1"
    ],
    "scope": "value",
    "security_groups": [
      "value1"
    ],
    "state": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ],
    "vlan_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListSubNetworkInterfaces/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    1. Request ID
    2. The value must be in standard UUID format.
    3. Constraints: N/A
    4. Default value: N/A
    5. Permission: N/A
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
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "55761e2d-8f72-42c0-9874-98e9885bf0fe",
    "previous_marker": "2be868f2-f7c9-48db-abc0-eea0b9105b0d"
  },
  "request_id": "e4cb9e3a-7b99-41c9-afd8-1630fe313299",
  "sub_network_interfaces": [
    {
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
    },
    {
      "created_at": "2020-05-19T01:16:31",
      "description": null,
      "id": "55761e2d-8f72-42c0-9874-98e9885bf0fe",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:c2:2c:ba",
      "parent_device_id": "1ab01f1d-4ef7-4d83-82be-802b3aca0223",
      "parent_id": "637748df-2986-4350-8303-95d259580fb3",
      "private_ip_address": "10.0.3.55",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "08278e6c-61ca-46c1-9fc3-0d4f6c12f193",
      "vlan_id": 799,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
