# ListSecurityGroups

This API is used to query all security groups of a tenant.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/security-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    Provides supplementary information about the security group. This field can be used to precisely filter security groups. Multiple descriptions can be specified for filtering.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. This field can be used to filter the security groups of an enterprise project.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
    To obtain the security groups bound to all enterprise projects of the user, set all_granted_eps.
  --id
    optional    array<string>    query    Security group ID. This field can be used to precisely filter security groups. Multiple IDs can be specified for filtering.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    Security group name. This field can be used to precisely filter security groups. Multiple names can be specified for filtering.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSecurityGroups/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSecurityGroups/v3 --skeleton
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
hcloud VPC ListSecurityGroups/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_groups.[N].id
    string    Security group ID, which uniquely identifies the security group.
    The value is in UUID format with hyphens (-).
  security_groups.[N].name
    string    Security group name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  security_groups.[N].description
    string    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  security_groups.[N].project_id
    string    ID of the project to which the security group belongs
  security_groups.[N].created_at
    string    Time when the security group is created
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_groups.[N].updated_at
    string    Time when the security group is updated
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_groups.[N].enterprise_project_id
    string    ID of the enterprise project to which the security group belongs.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  security_groups.[N].tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  security_groups.[N].tags.[N].value
    string    Tag value
  request_id
    string    Request ID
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
    "previous_marker": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3"
  },
  "request_id": "d31cb32ca06f3c1a294fa24e6cbc5a56",
  "security_groups": [
    {
      "created_at": "2019-10-16T11:11:14Z",
      "description": "~!@#¥",
      "enterprise_project_id": "0",
      "id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
      "name": "Sys-FullAccess--",
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "updated_at": "2020-03-25T10:53:46Z"
    },
    {
      "created_at": "2019-12-03T09:02:11Z",
      "description": "The security group is for general-purpose web servers and includes default rules that allow all inbound ICMP traffic and allow inbound traffic on ports 22, 3389, 80, and 443. This security group is suitable for ECSs that require remote login, public network ping, and website services.",
      "enterprise_project_id": "0",
      "id": "0b8cb773-197c-4c91-94f1-e051f0563e5a",
      "name": "test-sg",
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "updated_at": "2019-12-03T09:02:11Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
