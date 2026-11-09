# CreateDbCacheRule

This API is used to create a memory acceleration rule.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dbcache/rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dbcache_mapping_id
    required    string    body    **Definition**
    Memory acceleration mapping ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --key_columns.[N]
    required    array<string>    body    **Definition**
    Columns used by mapped keys
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --key_prefix
    required    string    body    **Definition**
    Key prefix
    **Constraints**
    The value can contain no more than 1,024 characters. key_prefix and target_database must be unique in the current mapping.
    **Range**
    N/A
    **Default Value**
    N/A
  --key_separator
    required    string    body    **Definition**
    Key separator of a mapping
    **Constraints**
    N/A
    **Range**
    Only one character is allowed.
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Name of a memory acceleration rule
    **Constraints**
    N/A
    **Range**
    The value can contain a maximum of 256 characters and must be unique in the current mapping.
    **Default Value**
    N/A
  --source_db_schema
    required    string    body    **Definition**
    Source database
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --source_db_table
    required    string    body    **Definition**
    Source database table
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --storage_type
    required    string    body    **Definition**
    Storage type of the destination database
    **Constraints**
    N/A
    **Range**
    hash
    **Default Value**
    N/A
  --target_database
    required    string    body    **Definition**
    Destination database
    **Constraints**
    N/A
    **Range**
    0–999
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
    If this parameter is not transferred, default value 2592000000 is used, indicating 30 days.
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

Run `hcloud GaussDBforNoSQL CreateDbCacheRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateDbCacheRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dbcache_mapping_id": "string",
    "key_columns": [
      {}
    ],
    "key_prefix": "string",
    "key_separator": "string",
    "name": "string",
    "source_db_schema": "string",
    "source_db_table": "string",
    "storage_type": "string",
    "target_database": "string",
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
hcloud GaussDBforNoSQL CreateDbCacheRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    ID of a memory acceleration rule
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
