# CreateTags

Adding a Tag

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource Type
  --action
    required    string    body    Tag adding mode
  --is_open
    required    boolean    body    Indicates whether to invoke external interfaces.
  --tags.[N].key
    required    string    body    Label key
  --tags.[N].value
    optional    string    body    Tag Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "is_open": true,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1836",
  "error_msg": "action is create or delete"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0203",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
