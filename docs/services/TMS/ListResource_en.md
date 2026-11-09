# ListResource

Use tags to filter instances
The tag management service needs to filter service instances by tag and display them in the list. Each service needs to provide the query capability.

- Service: TMS (TMS)
- API Version: v1
- Request: `POST /v1.0/resource-instances/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_types.[N]
    required    array<string>    body    Specifies the resource type. The value of this parameter is case sensitive, for example, **ecs**, **scaling_group**, **images**, **disk**, **vpcs**, **security-groups**, **shared_bandwidth**,**eip**, and **cdn**. For details, see the section "Appendix - Resource Types Supported by TMS".
  --tags.[N].key
    required    string    body    Specifies the tag key.
    The value can contain up to 36 characters including letters, numbers, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    Specifies tag values.Each value can contain up to 43 characters including letters, numbers, periods (.), hyphens (-), and underscores (_). It can be an empty string.
  --limit
    optional    integer    body    Specifies the number of records to be queried. If this parameter is not transferred, its default value is **200**. The maximum value of **limit** is **200** and the minimum value is **1**.
  --offset
    optional    integer    body    Specifies the index position. The query starts from the next data record specified by **offset**. The value must be a number and cannot be a negative number. The default value is **0**.
  --project_id
    optional    string    body    Specifies the project ID. This parameter is mandatory when **resource_type** is a region-specific service.
  --without_any_tag
    optional    boolean    body    Indicates whether to query only resources without tags. If this parameter is set to true, resources without tags are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud TMS ListResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS ListResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "offset": 0,
    "project_id": "string",
    "resource_types": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud TMS ListResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].project_id
    string    ProjectID
  resources.[N].project_name
    string    Specifies the **Project** name.
  resources.[N].resource_detail
    object    Specifies the resource details.
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_name
    string    Specifies the resource name.
  resources.[N].resource_type
    string    Specifies the resource type.
  resources.[N].tags.[N].key
    string    Specifies the tag key.
    The value can contain up to 36 characters including letters, numbers, hyphens (-), and underscores (_).
  resources.[N].tags.[N].value
    string    Specifies the tag value.The value can contain up to 43 characters including letters, numbers, periods (.), hyphens (-), and underscores (_). It can be an empty string.
  errors.[N].error_code
    string    Specifies the error code.
  errors.[N].error_msg
    string    Specifies the error message.
  errors.[N].project_id
    string    ProjectID
  errors.[N].resource_type
    string    Specifies the resource type.
  total_count
    integer    Specifies the total number of resources queried by tag.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ],
  "resources": [
    {
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_id": "b621f5ae-b5c1-49d7-a660-752c445434b4",
      "resource_name": "lhj1-volume-0001",
      "resource_type": "disk",
      "tags": [
        {
          "key": "ENV",
          "value": "dev"
        }
      ]
    },
    {
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_id": "87c9edc9-f66c-48b8-a22f-372b2e22d579",
      "resource_name": "lhj2-volume-0002",
      "resource_type": "disk",
      "tags": [
        {
          "key": "prod",
          "value": "disk"
        }
      ]
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
