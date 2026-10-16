# ListDatabaseVolumes

This API is used to query database storage usage.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/database-volume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --database_name
    optional    string    query    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    Cannot be a negative number.
    **Range**:
    1–200
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    0 - 10000
    **Default Value**:
    0
  --table_space_name
    optional    string    query    **Definition**:
    Default tablespace name of the database.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user_name
    optional    string    query    **Definition**:
    Username of a table.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListDatabaseVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDatabaseVolumes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "offset": 1,
    "table_space_name": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListDatabaseVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  database_volumes.[N].database_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  database_volumes.[N].table_space_name
    string    **Definition**:
    Default tablespace name of the database.
    **Range**:
    N/A
  database_volumes.[N].user_name
    string    **Definition**:
    Username of a table.
    **Range**:
    N/A
  database_volumes.[N].database_size
    string    **Definition**:
    Database storage size.
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Total number.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_volumes": [
    {
      "database_name": "postgres",
      "database_size": "201 MB",
      "table_space_name": "pg_default",
      "user_name": "rdsAdmin"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
