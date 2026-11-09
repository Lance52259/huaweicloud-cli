# ShowInstanceDatabasesForHtap

This API is used to query databases of a primary HTAP instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/htap/databases`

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
  --databases.[N]
    optional    array<string>    body    **Definition**
    
    Names of databases to be queried.
    
    **Constraints**
    
    Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed. For a fuzzy search, input just one database name.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --source_instance_id
    optional    string    body    **Definition**
    
    ID of the source instance whose database is to be queried. The value is compliant with the UUID format.
    
    **Constraints**
    
    The value contains 36 characters. Only letters and digits are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowInstanceDatabasesForHtap --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowInstanceDatabasesForHtap --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "databases": [
      {}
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
hcloud GaussDB ShowInstanceDatabasesForHtap --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N]
    array<string>    Database name.
  total_count
    integer    Number of databases.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    "INFORMATION_SCHEMA",
    "connections_db1_08759",
    "connections_db1_31465",
    "default",
    "information_schema",
    "system"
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
