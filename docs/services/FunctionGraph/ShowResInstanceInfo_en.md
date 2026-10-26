# ShowResInstanceInfo

This API is used to query resources.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{resource_type}}/resource-instances/{{action}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    path    Enabled or disabled.
  --resource_type
    required    string    path    Resource type. Enter functions here.
  --action
    optional    string    body    Query an action.
  --limit
    optional    string    body    Number of records displayed on each page.
  --matches.[N].key
    optional    string    body    Key
  --matches.[N].value
    optional    string    body    Value
  --offset
    optional    string    body    Query offset.
  --sys_tags.[N].key
    optional    string    body    Key.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Value.
  --without_any_tag
    optional    boolean    body    Whether to use tag-based filtering.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ShowResInstanceInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ShowResInstanceInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": "value",
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "action": "value",
    "project_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ShowResInstanceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail.detailId
    string    function urn
  resources.[N].tags.[N].key
    string    Key
  resources.[N].tags.[N].value
    string    Value
  resources.[N].sys_tags.[N].key
    string    Key
  resources.[N].sys_tags.[N].value
    string    Value
  resources.[N].resource_name
    string    Resource name.
  total_count
    integer    Number of resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {
        "detailId": "urn:fss:{region_id}:xxxx:function:default:test_xxx:latest"
      },
      "resource_id": "34e4516e-e324-412b-914e-c4e568c7d813",
      "resource_name": "test_v2_1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "df5edab8-c458-4a4c-b87b-a4d3b0a757ce"
        }
      ],
      "tags": []
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
