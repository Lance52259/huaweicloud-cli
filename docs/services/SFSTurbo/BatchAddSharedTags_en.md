# BatchAddSharedTags

This API is used to batch add tags for a specified file system.

A maximum of 20 tags can be added to a file system.
Tag keys added to the same file system must be unique.
This API is idempotent. If the file system already has the key you want to add, the tag will be updated.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/{{share_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --action
    required    string    body    Operation identifier. The value is **create**. Use **create** if you want to batch add tags to a file system.
  --tags.[N].key
    required    string    body    Tag key.
    
    It can contain a maximum of 128 characters.
    
    It cannot be left empty and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  --tags.[N].value
    required    string    body    Tag value.
    
    Each tag value can contain a maximum of 255 characters and can be an empty string.
    
    It cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo BatchAddSharedTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo BatchAddSharedTags --skeleton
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
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo BatchAddSharedTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
