# ListEastWestFirewall

This API is used to obtain east-west firewall information.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/firewall/east-west`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    The value must be a number.
    **Range**
    Greater than or equal to 0.
    **Default Value**
    The default value is **0**.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. The ID is the enterprise project ID planned based on organization conditions. You can obtain the enterprise project ID by referring to [How Do I Obtain an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    If no enterprise project is enabled, the value is 0.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListEastWestFirewall --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListEastWestFirewall --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListEastWestFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.object_id
    string    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is set to **0**, **object_id** is the ID of the protected object at the Internet border. If **type** is set to **1**, **object_id** is the ID of the protected object at the VPC border.  Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**
    N/A
  data.project_id
    string    **Definition**
    Project ID, which can be obtained by calling an API or from the console.  For details, see [Obtaining a Project ID](cfw_02_0015.xml).
    **Range**
    N/A
  data.status
    integer    **Definition**
    Protection status: The options are as follows:
    N/A
    **Range**
    **0**: Protection is enabled.
    **1**: Protection is not enabled.
  data.firewall_associated_subnets.[N].availability_zone
    string    **Definition**
    ID of the AZ where a subnet is located, which is obtained from an endpoint. For details, see [Endpoints](cfw_02_0000.xml).
    **Range**
    N/A
  data.firewall_associated_subnets.[N].cidr
    string    **Definition**
    CIDR block of a VPC.
    **Range**
    10.0.0.0/8~24
    172.16.0.0/12~24
    192.168.0.0/16~24
  data.firewall_associated_subnets.[N].name
    string    **Definition**
    Subnet name.
    **Range**
    N/A
  data.firewall_associated_subnets.[N].id
    string    **Definition**
    Subnet ID.
    **Range**
    N/A
  data.firewall_associated_subnets.[N].gateway_ip
    string    **Definition**
    Subnet gateway.
    **Range**
    IP address in the subnet CIDR block
  data.firewall_associated_subnets.[N].vpc_id
    string    **Definition**
    UUID generated during VPC creation
    **Range**
    N/A
  data.firewall_associated_subnets.[N].ipv6_enable
    boolean    **Definition**
    Whether IPv6 is supported.
    **Range**
    - **true**: Yes
    - **false**: No
  data.er.id
    string    **Definition**
    Enterprise router ID, which is generated when an enterprise router is created.
    **Range**
    N/A
  data.er.name
    string    **Definition**
    Enterprise router name.
    **Range**
    N/A
  data.er.project_id
    string    **Definition**
    Project ID, which can be obtained by calling an API or from the console.  For details, see [Obtaining a Project ID](cfw_02_0015.xml).
    **Range**
    N/A
  data.er.attachment_id
    string    **Definition**
    Connection ID of an enterprise router. This connection is used to connect the firewall and the enterprise router. This field can be used to obtain the connection details on the connection management page after querying a specified enterprise router by its ID on the Enterprise Router page.
    **Range**
    N/A
  data.inspection_vpc.id
    string    **Definition**
    Random UUID generated when an inspection VPC is created.
    **Range**
    N/A
  data.inspection_vpc.name
    string    **Definition**
    Inspection VPC name.
    **Range**
    N/A
  data.inspection_vpc.cidr
    string    **Definition**
    CIDR block of a VPC.
    **Range**
    10.0.0.0/8~24
    172.16.0.0/12~24
    192.168.0.0/16~24
  data.protect_infos.[N].protected_resource_type
    integer    **Definition**
    Protected resource type.
    **Range**
    - **0**: VPC
    - **1**: VGW
    - **2**: VPN
    - **3**: PEERING
  data.protect_infos.[N].protected_resource_name
    string    **Definition**
    Protected resource name.
    **Range**
    N/A
  data.protect_infos.[N].protected_resource_id
    string    **Definition**
    Protected resource ID.
    **Range**
    N/A
  data.protect_infos.[N].protected_resource_nat_name
    string    **Definition**
    Name of the NAT gateway to be protected. The professional edition supports NAT rules.
    **Range**
    N/A
  data.protect_infos.[N].protected_resource_nat_id
    string    **Definition**
    ID of the NAT gateway to be protected. The professional edition supports NAT rules.
    **Range**
    N/A
  data.protect_infos.[N].protected_resource_project_id
    string    **Definition**
    Tenant ID of a protected resource. The firewall supports cross-account protection.
    **Range**
    N/A
  data.protect_infos.[N].protected_resource_mode
    string    **Definition**
    Protected resource mode. Its value is **er**.
    **Range**
    N/A
  data.protect_infos.[N].status
    integer    **Definition**
    Protection status of the resource.
    **Range**
    - **0**: associated
    - **1**: not associated
  data.total
    integer    **Definition**
    Total number of protected VPCs.
    **Range**
    N/A
  data.offset
    integer    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Range**
    Greater than or equal to 0.
  data.limit
    integer    **Definition**
    Number of records displayed on each page.
    **Range**
    1-1024
  data.mode
    string    **Definition**
    Protection mode. Its value is **er**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "er": {
      "attachment_id": "e978c028-0ccf-4168-a015-0094ac631e88",
      "id": "f0f5275a-40aa-4d1e-ac78-2550f7818d43",
      "name": "er",
      "project_id": "5c69cf330cda42369cbd726ee1bc5e76"
    },
    "inspection_vpc": {
      "cidr": "10.13.13.0/24",
      "id": "3baa2248-03d4-47ac-aefa-ec6f9a30ed80",
      "name": "inspection-vpc"
    },
    "limit": 50,
    "mode": "er",
    "object_id": "6cc31075-0b03-461d-aa3a-73c4765bf9ac",
    "offset": 0,
    "project_id": "5c69cf330cda42369cbd726ee1bc5e76",
    "protect_infos": [
      {
        "protected_resource_id": "09b26b83-4b7c-499f-805b-50820900cd9f",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-4",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "2956f917-af18-44a2-a0f2-f592633d4431",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-t3",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "69d4c81f-80bd-4c28-9074-f26b400b3a34",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-t2",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "e1b18d3e-8f7d-4c4e-a326-37db7bd89a3a",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-t1",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "f91c1747-1325-4b39-9d58-7fac0bd2786f",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-5",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "bd556a7d-447e-49eb-be17-f93af09769f5",
        "protected_resource_mode": "er",
        "protected_resource_name": "inspct-a",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 1
      }
    ],
    "status": 0,
    "total": 6
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
