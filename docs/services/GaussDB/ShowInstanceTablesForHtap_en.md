# ShowInstanceTablesForHtap

This API is used to query tables of a primary HTAP instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/htap/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Standard HTAP instance ID, which is compliant with the UUID format.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --limit
    optional    string    query    **Definition**
    
    Number of records to be queried.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    100
  --offset
    optional    string    query    **Definition**
    
    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If the value is set to **0**, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    0
  --filter_type
    required    string    body    **Definition**
    
    Table blacklist or whitelist setting. **include_tables**: whitelist; **exclude_tables**: blacklist.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --source_instance_id
    required    string    body    **Definition**
    
    ID of the source instance whose database is to be queried. The value is compliant with the UUID format.
    
    **Constraints**
    
    The value contains 36 characters. Only letters and digits are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --database_tables.[N].database
    optional    string    body    **Definition**
    
    Name of the database to be queried.
    
    **Constraints**
    
    Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --database_tables.[N].tables.[N]
    optional    array<string>    body    **Definition**
    
    Names of the data tables to be queried.
    
    **Constraints**
    
    Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --selected_tables.[N].database
    optional    string    body    **Definition**
    
    Name of the database to be queried.
    
    **Constraints**
    
    Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --selected_tables.[N].tables.[N]
    optional    array<string>    body    **Definition**
    
    Names of the data tables to be queried.
    
    **Constraints**
    
    Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowInstanceTablesForHtap --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowInstanceTablesForHtap --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_tables": [
      {
        "database": "string",
        "tables": [
          {}
        ]
      }
    ],
    "filter_type": "string",
    "selected_tables": [
      {
        "database": "string",
        "tables": [
          {}
        ]
      }
    ],
    "source_instance_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowInstanceTablesForHtap --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tables.[N]
    array<string>    **Definition**
    
    Table names.
    
    **Default Value**
    
    N/A
  total_count
    integer    **Definition**
    
    Number of databases.
    
    **Default Value**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tables": [
    "test_table1",
    "test_table2",
    "test_table3",
    "test_table4",
    "test_table5",
    "test_table6"
  ],
  "total_count": 6
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
