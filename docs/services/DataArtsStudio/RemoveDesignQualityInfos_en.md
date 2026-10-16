# RemoveDesignQualityInfos

Clears the quality rule of a table.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/design/{{table_id}}/qualities`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --table_id
    required    string    path    Table ID, which is a string
  --table_type
    required    string    query    Table type. The default value is Service table. TABLE_MODEL (service table (logical entity/physical table), AGGREGATION_LOGIC_TABLE (summary table), FACT_LOGIC_TABLE (fact table), and DIMENSION_LOGIC_TABLE (dimension table).
    - TABLE_MODEL
    - AGGREGATION_LOGIC_TABLE
    - FACT_LOGIC_TABLE
    - DIMENSION_LOGIC_TABLE
```

## Examples

1. Run `hcloud DataArtsStudio RemoveDesignQualityInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio RemoveDesignQualityInfos --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "table_id": "value"
  },
  "query": {
    "table_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio RemoveDesignQualityInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value
    boolean    Indicates whether the alarm is cleared successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": true
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
