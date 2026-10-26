# ListSharesByTag

Querying the File System List by Tag

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation type of querying the file system list by tag. The value can only be "filter" or "count."
  --limit
    optional    string    body    Sets the maximum number of returned file systems.
  --matches.[N].key
    optional    string    body    Tag key.
    
    It can contain a maximum of 128 characters.
    
    It cannot be left empty and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  --matches.[N].value
    optional    string    body    Tag value.
    
    Each tag value can contain a maximum of 255 characters and can be an empty string.
    
    It cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  --offset
    optional    string    body    Sets the offset of the returned file system.
  --tags.[N].key
    optional    string    body    Tag key.
    
    A key can contain a maximum of 128 characters and cannot be left blank.
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values. Each value can contain a maximum of 255 characters. An empty list of values can match with any value. All values of a tag key are in the OR relationship.
  --without_any_tag
    optional    boolean    body    No tag is included. If this parameter is set to true, all resources without tags are queried. In this case, the tags parameter is ignored. If this parameter is set to false or is not specified, this condition does not take effect. That is, all resources are returned or resources are filtered by tags or matches.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo ListSharesByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo ListSharesByTag --skeleton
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
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo ListSharesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_name
    string    Resource Name
  resources.[N].resource_detail
    string    Resource details
  resources.[N].tags.[N].key
    string    Tag key.
    
    It can contain a maximum of 128 characters.
    
    It cannot be left empty and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  resources.[N].tags.[N].value
    string    Tag value.
    
    Each tag value can contain a maximum of 255 characters and can be an empty string.
    
    It cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  total_count
    integer    Sets the offset of the returned file system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": "string",
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
