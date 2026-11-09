# UpdateDbCacheRule

This API is used to modify a memory acceleration rule.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dbcache/rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dbcache_rule_id
    required    string    body    **Definition**
    ID of a memory acceleration rule
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --value_columns.[N]
    required    array<string>    body    **Definition**
    Columns used by mapped values
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ttl
    optional    string    body    **Definition**
    Lifetime of a key (unit: ms)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    2592000000: 30 days
  --value_separator
    optional    string    body    **Definition**
    Value separator of a mapping
    **Constraints**
    Only one character is allowed.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL UpdateDbCacheRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL UpdateDbCacheRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dbcache_rule_id": "string",
    "ttl": "string",
    "value_columns": [
      {}
    ],
    "value_separator": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL UpdateDbCacheRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
