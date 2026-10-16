# ListTableDefinitions

This API is used to query the definition information of a specified table.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/list-table-definition`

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
    required    string    query    **Definition** :
    Database name.
    **Constraints** :
    N/A
    **Range** :
    N/A
    **Default Value** :
    N/A
  --table_name
    required    string    query    **Definition** :
    Table name.
    **Constraints** :
    N/A
    **Range** :
    N/A
    **Default Value** :
    N/A
  --schema_name
    optional    string    query    **Definition** :
    Schema name.
    **Constraints** :
    N/A
    **Range** :
    N/A
    **Default Value** :
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListTableDefinitions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTableDefinitions --skeleton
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
    "schema_name": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListTableDefinitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  table_definitions.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  table_definitions.[N].table_definition
    string    **Definition**:
    Database table definition information.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "table_definitions": [
    {
      "schema_name": "public",
      "table_definition": "CREATE TABLE t1 (id INT);"
    },
    {
      "schema_name": "test_schema",
      "table_definition": "CREATE TABLE t2 (name VARCHAR(255));"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
