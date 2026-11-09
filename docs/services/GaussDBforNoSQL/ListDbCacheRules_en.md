# ListDbCacheRules

This API is used to query memory acceleration rules and details.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dbcache/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListDbCacheRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListDbCacheRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListDbCacheRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dbcache_mapping_id
    string    **Definition**
    Memory acceleration mapping ID
    **Range**
    N/A
  rules.[N].id
    string    **Definition**
    ID of a memory acceleration rule
    **Range**
    N/A
  rules.[N].key_columns.[N]
    array<string>    **Definition**
    Columns used by mapped keys
    **Range**
    N/A
  rules.[N].key_prefix
    string    **Definition**
    Key prefix
    **Range**
    N/A
  rules.[N].key_separator
    string    **Definition**
    Key separator of a mapping
    **Range**
    N/A
  rules.[N].name
    string    **Definition**
    Name of a memory acceleration rule
    **Range**
    N/A
  rules.[N].source_db_schema
    string    **Definition**
    Source database
    **Range**
    N/A
  rules.[N].source_db_table
    string    **Definition**
    Source database table
    **Range**
    N/A
  rules.[N].status
    string    **Definition**
    Status of a memory acceleration rule
    **Range**
    - normal: A memory acceleration rule is normal.
    - createfail: A memory acceleration rule failed to be created.
  rules.[N].storage_type
    string    **Definition**
    Storage type of the destination database
    **Range**
    hash
  rules.[N].target_database
    string    **Definition**
    Destination database
    **Range**
    N/A
  rules.[N].ttl
    string    **Definition**
    Lifetime of a key (unit: ms) If this parameter is not transferred, default value -1 is used, indicating permanent storage.
    **Range**
    N/A
  rules.[N].value_columns.[N]
    array<string>    **Definition**
    Columns used by mapped values
    **Range**
    N/A
  rules.[N].value_separator
    string    **Definition**
    Value separator of a mapping
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total number of records
    **Range**
    N/A
```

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
