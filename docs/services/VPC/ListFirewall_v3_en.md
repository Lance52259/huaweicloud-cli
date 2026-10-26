# ListFirewall

Querying Network ACLs

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/firewalls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Whether to enable the ACL.
  --enterprise_project_id
    optional    array<string>    query    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  --id
    optional    array<string>    query    Unique ID of an ACL, which can be used to filter the ACL. Multiple IDs can be specified for filtering.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    Name of an ACL, which can be used to filter the ACL. Multiple names can be specified for filtering.
  --status
    optional    string    query    Status of an ACL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListFirewall/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListFirewall/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListFirewall/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewalls.[N].id
    string    Unique ID of a Network ACL
    The value must be in standard UUID format.
  firewalls.[N].name
    string    Network ACL name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewalls.[N].description
    string    Network ACL description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewalls.[N].project_id
    string    Project ID
  firewalls.[N].created_at
    string    Time (UTC) when the ACL is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  firewalls.[N].updated_at
    string    Time (UTC) when the ACL is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  firewalls.[N].admin_state_up
    boolean    Whether to enable the ACL. 
    The value can be true (enabled) or false (disabled). The default value is true.
  firewalls.[N].status
    string    The Status of the ACL.
  firewalls.[N].enterprise_project_id
    string    ID of the enterprise project to which the ACL belongs.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  firewalls.[N].tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  firewalls.[N].tags.[N].value
    string    Tag value
  firewalls.[N].associations.[N].virsubnet_id
    string    ID of the subnet associated to the ACL.
  firewalls.[N].type
    string    Definition:
      Type of the subnet that can be associated with a network ACL.
    Range:
      normal: The network ACL can be associated with common subnets. This is the default value.
      clouddcn: The network ACL can be associated with CloudDCN subnets.
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewalls": [
    {
      "admin_state_up": true,
      "associations": [
        {
          "virsubnet_id": "8359e5b0-353f-4ef3-a071-98e67a34a143"
        }
      ],
      "created_at": "2022-04-07T07:30:46",
      "description": "network_acl_test1",
      "enterprise_project_id": "158ad39a-dab7-45a3-9b5a-2836b3cf93f9",
      "id": "e9a7731d-5bd9-4250-a524-b9a076fd5629",
      "name": "network_acl_test1",
      "project_id": "9476ea5a8a9849c38358e43c0c3a9e12",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2022-04-07T07:30:46"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
