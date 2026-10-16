# ListSecurityDlfDataWareHouses

This API is used to query the DataArts Factory data connections that support fine-grained authentication.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/fgac/dlf/datawarehouses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

```bash
hcloud DataArtsStudio ListSecurityDlfDataWareHouses --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dw_lists.[N].dw_id
    string    Data connection ID
  dw_lists.[N].dw_name
    string    Data connection name
  dw_lists.[N].dw_type
    string    Data connection type
      * Hive
      * GaussDB(DWS)
      * Spark
  dw_lists.[N].dw_config.fgac_flag
    boolean    Whether to enable fine-grained authentication. Value **true** means to enable it, and **false** means to disable it.
  dw_lists.[N].dw_config.fgac_type
    string    Fine-grained authentication type. This parameter is valid only if fine-grained authentication is enabled. Value **0** indicates fine-grained authentication for the development mode, which supports script execution and job test in DataArts Factory. Value **1** indicates fine-grained authentication for the scheduling mode, which supports script execution, job test, and job execution in DataArts Factory.
  dw_lists.[N].dw_config.fgac_conn_status
    string    Data source connectivity test status
      * UNKNOWN - not tested
      * TESTING - testing
      * SUCCESS - successful
      * FAILED - failed
  dw_lists.[N].dw_config.fgac_conn_test_time
    integer    Time of the last connectivity test
  dw_lists.[N].dw_config.fgac_conn_test_error
    string    Error message for the connectivity test failure. If the connectivity test is successful or has not been performed, the error message is an empty string.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dw_lists": [
    {
      "dw_config": {
        "fgac_conn_status": "SUCCESS",
        "fgac_conn_test_error": "",
        "fgac_conn_test_time": 1709175082675,
        "fgac_flag": false,
        "fgac_type": "0"
      },
      "dw_id": "7c8a2d85d917492bb3195377cd9c36be",
      "dw_name": "hive",
      "dw_type": "HIVE"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
