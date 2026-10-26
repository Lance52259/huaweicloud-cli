# BatchDeleteServerTags

- This API is used to delete tags from a specified ECS in a batch.

- The Tag Management Service (TMS) uses this API to batch manage the tags of an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 01 /v1/{{project_id}}/cloudservers/{{server_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --action
    required    string    body    Specifies the operation. (Only lowercase letters are supported.) For example, delete indicates the deletion operation.
  --tags.[N].key
    required    string    body    Specifies the tag key.
    
    Cannot be left blank.
    Must be unique for each resource.
    Contains a maximum of 36 characters.
    Must be unique and cannot be left blank.
  --tags.[N].value
    optional    string    body    Specifies the tag value.
    
    Contains a maximum of 43 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS BatchDeleteServerTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS BatchDeleteServerTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS BatchDeleteServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
