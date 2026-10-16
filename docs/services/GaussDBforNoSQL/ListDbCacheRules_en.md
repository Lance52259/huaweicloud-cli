# ListDbCacheRules

This API is used to query memory acceleration rules and details.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dbcache/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dbcache_mapping_id
    required    string    query    **Definition**
    Memory acceleration mapping ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    100
  --offset
    optional    string    query    **Definition**
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    The value must be a non-negative number.
    **Range**
    N/A
    **Default Value**
    0: The query starts from the first data record.
  --rule_id
    optional    string    query    **Definition**
    ID of a memory acceleration rule
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_name
    optional    string    query    **Definition**
    Name of a memory acceleration rule. If the name starts with "", fuzzy search results are returned. If you enter a valid name, an exact result is returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --source_db_schema
    optional    string    query    **Definition**
    Source database name. If the name starts with "", fuzzy search results are returned. If you enter a valid name, an exact result is returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --source_db_table
    optional    string    query    **Definition**
    Source database table name. If the name starts with "", fuzzy search results are returned. If you enter a valid name, an exact result is returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDBforNoSQL ListDbCacheRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListDbCacheRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dbcache_mapping_id": "value",
    "limit": "value",
    "offset": "value",
    "rule_id": "value",
    "rule_name": "value",
    "source_db_schema": "value",
    "source_db_table": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListDbCacheRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dbcache_mapping_id": "0231e002-d278-4df8-815c-8284164168e5",
  "rules": [
    {
      "id": "0231e002-d278-4df8-815c-8284164168e5",
      "key_columns": [
        "sno",
        "sname",
        "age"
      ],
      "key_separator": ":",
      "name": "dbcache_rule_01",
      "source_db_schema": "test",
      "source_db_table": "student_t",
      "status": "normal",
      "storage_type": "hash",
      "target_database": "0",
      "ttl": "10000",
      "value_columns": [
        "sno",
        "sname",
        "age"
      ]
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
