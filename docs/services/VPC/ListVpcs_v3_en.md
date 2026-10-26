# ListVpcs

This API is used to query VPCs.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/vpcs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cidr
    optional    array<string>    query    VPC CIDR block, which can be used to filter VPCs.
  --description
    optional    array<string>    query    Supplementary information about the VPC, which can be used to filter VPCs.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  --id
    optional    array<string>    query    VPC ID, which can be used to filter VPCs.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    VPC name, which can be used to filter VPCs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListVpcs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVpcs/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cidr": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListVpcs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  vpcs.[N].id
    string    VPC ID, which uniquely identifies the VPC.
    The value is in UUID format with hyphens (-).
  vpcs.[N].name
    string    VPC name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  vpcs.[N].description
    string    Provides supplementary information about the VPC.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  vpcs.[N].cidr
    string    Available VPC CIDR blocks.
    The value can be:
    - 10.0.0.0/8-10.255.255.240/28
    - 172.16.0.0/12-172.31.255.240/28
    - 192.168.0.0/16-192.168.255.240/28
    If cidr is not specified, the default value is "".
    The value must be in IPv4 CIDR format, for example, 192.168.0.0/16.
  vpcs.[N].extend_cidrs.[N]
    array<string>    Secondary CIDR blocks of VPCs.
    The value can be:
    Currently, only IPv4 CIDR blocks are supported.
  vpcs.[N].status
    string    VPC status.
    The value can be PENDING (indicates that the VPC is being created) or ACTIVE (indicates that the VPC is created successfully).
  vpcs.[N].project_id
    string    ID of the project to which the VPC belongs
  vpcs.[N].enterprise_project_id
    string    ID of the enterprise project to which the VPC belongs.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  vpcs.[N].created_at
    string    Time when the VPC is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  vpcs.[N].updated_at
    string    Time when the VPC is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  vpcs.[N].cloud_resources.[N].resource_type
    string    Resource type
  vpcs.[N].cloud_resources.[N].resource_count
    integer    Number of resources
  vpcs.[N].tags.[N].key
    string    1. Tag key.
    2. A tag key contains a maximum of 36 Unicode characters. A tag key cannot be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  vpcs.[N].tags.[N].value
    string    1. Tag value
    2. A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  vpcs.[N].block_service_endpoint_states
    string    Definition: By default, resources in a VPC can access service endpoints over a private network. Enabling this function disables private network access. 
    Cloud services, including SWR, LTS, HSS, AOM, APM, OBS, and API Gateway, cannot be accessed.
    Range:
    off: disabled
    on: enabled
  vpcs.[N].enable_network_address_usage_metrics
    boolean    Definition: Whether to monitor the IPv4 address usage of all subnets in a VPC.
    Range:
    true: enabled
    false: disabled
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
    "current_count": 3,
    "previous_marker": "01da5a65-0bb9-4638-8ab7-74c64e24a9a7"
  },
  "request_id": "9c1838ba498249547be43dd618b58d27",
  "vpcs": [
    {
      "cidr": "192.168.0.0/16",
      "cloud_resources": [
        {
          "resource_count": 1,
          "resource_type": "routetable"
        },
        {
          "resource_count": 0,
          "resource_type": "virsubnet"
        }
      ],
      "created_at": "2020-06-16T02:32:18Z",
      "description": "",
      "enterprise_project_id": "0",
      "extend_cidrs": [],
      "id": "01da5a65-0bb9-4638-8ab7-74c64e24a9a7",
      "name": "API-PERF-TEST-14bd44c121",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2020-06-16T02:32:18Z"
    },
    {
      "cidr": "192.168.0.0/16",
      "cloud_resources": [
        {
          "resource_count": 1,
          "resource_type": "routetable"
        },
        {
          "resource_count": 1,
          "resource_type": "virsubnet"
        }
      ],
      "created_at": "2020-06-15T06:29:40Z",
      "description": "",
      "enterprise_project_id": "0",
      "extend_cidrs": [],
      "id": "43fd79b0-f7d7-4e9b-828b-2d4d7bfae428",
      "name": "API-PERF-TEST_m2n33",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2020-06-15T06:29:41Z"
    },
    {
      "cidr": "192.168.0.0/16",
      "cloud_resources": [
        {
          "resource_count": 1,
          "resource_type": "routetable"
        },
        {
          "resource_count": 0,
          "resource_type": "virsubnet"
        }
      ],
      "created_at": "2020-06-16T02:32:33Z",
      "description": "",
      "enterprise_project_id": "0",
      "extend_cidrs": [],
      "id": "5ed053ba-b46c-4dce-a1ae-e9d8a7015f21",
      "name": "API-PERF-TEST-c34b1c4b12",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2020-06-16T02:32:33Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
