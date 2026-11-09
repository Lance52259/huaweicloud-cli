# BatchDeleteResourceShareTags

This API is used to delete the specified tags from resource shares.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/{{resource_share_id}}/tags/delete`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_share_id
    required    string    path    ID of the resource share.
  --tags.[N].key
    required    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    Tag value. You can set the tag value to an empty string but not null.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM BatchDeleteResourceShareTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM BatchDeleteResourceShareTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM BatchDeleteResourceShareTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
