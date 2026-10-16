# ShowDataFilteringResult

This API is used to obtain the data filtering verification result.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/job/{{job_id}}/data-filtering/result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --query_id
    required    string    query    ID of the data filtering verification request.
```

## Examples

```bash
hcloud DRS ShowDataFilteringResult/v5 --cli-profile=profileName --project_id=value --job_id=value --query_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success_count
    integer    Number of data filtering rules that are successfully verified.
  failed_count
    integer    Number of data filtering rules that fail to be verified.
  db_object_filtering_result.[N].db_name
    string    Database name.
  db_object_filtering_result.[N].schema_name
    string    Schema name.
  db_object_filtering_result.[N].table_name
    string    Table name.
  db_object_filtering_result.[N].is_success
    boolean    Data filtering verification result.
  db_object_filtering_result.[N].message
    string    If **is_success** is set to **false**, a message is returned, indicating the verification failure cause.
  db_object_filtering_result.[N].source
    string    Comparison source.
    - **job** indicates the data filtering during synchronization.
    - **compare** indicates the data filtering during comparison.
  db_object_filtering_result.[N].target_result
    string    Indicates the result for verifying the comparison condition filtering on the destination database.
  db_object_filtering_result.[N].source_result
    string    Indicates the result for verifying the comparison condition filtering on the source database.
  db_object_filtering_result.[N].target_message
    string    Indicates the cause of the failure to verify the comparison condition filtering on the destination database.
  db_object_filtering_result.[N].source_message
    string    Indicates the cause of the failure to verify the comparison condition filtering on the source database.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_object_infos": [
    {
      "db_name": "testDb",
      "is_success": true,
      "message": null,
      "schema_name": "testSchema",
      "table_name": "testTable"
    },
    {
      "db_name": "testDb",
      "is_success": false,
      "message": "DATA_TRANSFORMATION_ALREADY_EXISTED",
      "schema_name": "testSchema",
      "table_name": "testTable"
    }
  ],
  "failed_count": 1,
  "is_force_refresh": false,
  "success_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
