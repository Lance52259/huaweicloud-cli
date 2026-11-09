# ListDesktopByTags

Filters desktops by tag. This API has been deprecated. Use post /v2/{project_id}/desktops/resource-instances/action instead.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    The value **filter** indicates pagination query. The value **count** indicates that the total number of query results meeting the search criteria will be returned.
  --limit
    optional    string    body    The default value is **1,000**.
  --matches.[N].key
    optional    string    body    Field to be matched during the search.
  --matches.[N].value
    optional    string    body    Value to be matched during the search. If **key** is set to **resource_name**, fuzzy match is used.
  --not_tags.[N].key
    optional    string    body    Tag key.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Tag value.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Tag value.
  --offset
    optional    string    body    The default value is **0**.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value.
  --tags_any.[N].key
    optional    string    body    Tag key.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Tag value.
  --without_any_tag
    optional    boolean    body    Any tag is included. If this parameter is set to **true**, all resources without tags are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "limit": "string",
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
    "offset": "string",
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
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Offset of the specified information list query. The default value is **0**.
  resources.[N].resource_detail
    string    Desktop information.
  resources.[N].resource_id
    string    Desktop ID.
  resources.[N].resource_name
    string    Desktop name.
  resources.[N].tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  resources.[N].tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  total_count
    integer    Quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "offset": 0,
  "resources": [
    {
      "resource_id": "4dcadc5a-c2e6-458f-913e-df2aa7e93a97",
      "resource_name": "TEST",
      "tags": [
        {
          "key": "env_type",
          "value": "PerfTest"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
