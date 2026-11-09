# BatchDeleteDedicatedHostTags

This API is used to add tags to a specified DeH in batches. Tag Management Service (TMS) uses this API to batch add tags to a DeH.

- Service: DeH (DeH)
- API Version: v1
- Request: `POST 01 /v1.0/{{project_id}}/dedicated-host-tags/{{dedicated_host_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dedicated_host_id
    required    string    path    -
  --action
    required    string    body    -
  --tags.[N].key
    required    string    body    -
  --tags.[N].value
    required    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DeH BatchDeleteDedicatedHostTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH BatchDeleteDedicatedHostTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "dedicated_host_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DeH BatchDeleteDedicatedHostTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
