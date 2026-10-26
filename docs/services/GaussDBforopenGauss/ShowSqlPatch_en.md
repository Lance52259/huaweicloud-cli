# ShowSqlPatch

This API is used to query SQL patch information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-patch`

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
  --node_id
    required    string    query    **Definition** :
    Node ID.
    **Constraints** :
    N/A
    **Range** :
    The value must contain 32 characters (including letters, digits, hyphens (-), or backslashes (\)), followed by no and then 14 or 20.
    **Default Value** :
    N/A
  --sql_id
    required    string    query    **Definition** :
    ID of the slow SQL statement.
    **Constraints** :
    N/A
    **Range** :
    The value must consist of digits only and be 1 to 256 characters in length.
    **Default Value** :
    N/A
  --database_name
    optional    string    query    **Definition** :
    Database name. This parameter is optional in slow SQL scenarios and mandatory in other scenarios.
    **Constraints** :
    The name cannot be that of a template database. It must be an existing database name.
    Template databases include template0, template1.
    **Range** :
    The value can contain 0 to 63 characters, including only letters, digits, underscores (_), and dollar signs ($). The value cannot start with a digit.
    **Default Value** :
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowSqlPatch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowSqlPatch --skeleton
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
    "database_name": "value",
    "node_id": "value",
    "sql_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowSqlPatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  patch_name
    string    **Definition**:
    Patch name.
    **Range**:
    N/A
  hint
    string    **Definition**:
    Patch content (Hint text). Leave this field empty for ABORT SQL patches.
    **Range**:
    N/A
  patch_status
    string    **Definition**:
    Patch status.
    **Range**:
    - enabled: indicates that the SQL patch is valid.
    - disabled: indicates that the SQL patch is invalid.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hint": "indexscan(t1)",
  "patch_name": "patch1",
  "patch_status": "enabled/disabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
