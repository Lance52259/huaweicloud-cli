# BatchCreateTags

This API is used to add resource tags (such as stream tags) in batches. This API is idempotent. When you are creating tags, if there are duplicate keys in the request body, an error is reported. During tag creation, duplicate keys are not allowed. If a key already exists in the database, its value will be overwritten by the new duplicate key.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/stream/{{stream_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_id
    required    string    path    Stream ID
  --action
    required    string    body    Operation to be performed. The value can be **create** only.
    
    - **create**: batch creation
  --tags.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags.[N].value
    optional    string    body    Value.
    
    - It can contain a maximum of 43 characters.
    
    - It can contain uppercase and lowercase letters, digits, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
    
    - It can only contain digits, letters, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS BatchCreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS BatchCreateTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "stream_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS BatchCreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
