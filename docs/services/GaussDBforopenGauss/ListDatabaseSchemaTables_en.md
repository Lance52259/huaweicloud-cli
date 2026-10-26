# ListDatabaseSchemaTables

This API is used to query the database tables of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --db_name
    required    string    query    **Definition**:
    Database name.
    **Constraints**:
    The name cannot be a template database and must be an existing database name.
    Template databases include postgres, template0, template1, templatea, template_pdb, and templatem.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --schema_name
    required    string    query    **Definition**:
    Schema name.
    **Constraints**:
    The name cannot be public or information_schema, and must be an existing schema name.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records displayed per page.
    **Constraints**:
    N/A
    **Range**:
    [1, 200]
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Offset where the query starts.
    **Constraints**:
    N/A
    **Range**:
    [0~2147483647)
    **Default Value**:
    0
  --table_name_keyword
    optional    string    query    **Definition**:
    Table name keyword.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListDatabaseSchemaTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDatabaseSchemaTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "schema_name": "value",
    "table_name_keyword": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListDatabaseSchemaTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  database_tables.[N].table_name
    string    **Definition**：
    Table name.
    **Range**：
    N/A
  total_count
    integer    **Definition**：
    Total number of database tables.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_tables": [
    {
      "table_name": "rds-test"
    },
    {
      "table_name": "testdb1"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
