# ConfirmTmsResourceInstances

To filter instances using tags, the Tag Management Service needs to provide the capability to filter service instances by tags and display them in a list. Each service must also provide the query capability.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/{{resource_type}}/resource-instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Definition**
    Resource type. Currently, only **waf-instance** and **waf** are supported.
    **Constraints**
    N/A
    **Range**
    - waf
    - waf-instance
    **Default Value**
    N/A
  --action
    optional    string    body    Operation ID.
  --limit
    optional    integer    body    Number of query records. The default value of this parameter is **1000**.
  --matches.[N].key
    optional    string    body    Tag key.
  --matches.[N].value
    optional    string    body    Tag value.
  --not_tags.[N].key
    optional    string    body    Tag key.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Tag value list.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Tag value list.
  --offset
    optional    integer    body    Index position. The default value is **0**.
  --sys_tags.[N].key
    optional    string    body    Tag key.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Tag value list.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value list.
  --tags_any.[N].key
    optional    string    body    Tag key.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Tag value list.
  --without_any_tag
    optional    string    body    Identifier of resources without any tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ConfirmTmsResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ConfirmTmsResourceInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "offset": 0,
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": "string"
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ConfirmTmsResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of resources.
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].resource_detail
    object    Resource details.
  resources.[N].tags.[N].key
    string    Tag key.
  resources.[N].tags.[N].value
    string    Tag value.
  resources.[N].sysTags.[N].key
    string    Tag key.
  resources.[N].sysTags.[N].value
    string    Tag value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {
        "create_time": "2023-09-01T10:00:00Z",
        "status": "running",
        "type": "ECS"
      },
      "resource_id": "res-123456",
      "resource_name": "server-01",
      "sysTags": [
        {
          "key": "sys_owner",
          "value": "system"
        }
      ],
      "tags": [
        {
          "key": "environment",
          "value": "production"
        },
        {
          "key": "department",
          "value": "IT"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
