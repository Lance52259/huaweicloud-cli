# CountResourcesByTags

Querying the Number of Resource Instances

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/{{resource_type}}/resource-instances/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Resource type
  --matches.[N].key
    optional    string    body    Key
  --matches.[N].value
    optional    string    body    Value
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].values.[N]
    optional    array<string>    body    Values
  --without_any_tag
    optional    boolean    body    Whether any label is not contained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CountResourcesByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CountResourcesByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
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
    "project_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CountResourcesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
