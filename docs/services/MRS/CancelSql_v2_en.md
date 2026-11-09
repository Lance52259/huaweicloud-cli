# CancelSql

This API is used to cancel the execution task of a SQL statement in the MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/sql-execution/{{sql_id}}/cancel`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --sql_id
    required    string    path    SQL execution ID, that is, **sql_id** in the return result of **Submitting a SQL Statement**.
```

## Examples

```bash
hcloud MRS CancelSql/v2 --cli-profile=profileName --project_id=value --cluster_id=value --sql_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    Error information.
  status
    string    SQL cancelation result.
    
    Note:
    By default, **SUCCEED** is returned. **SUCCEED** is also returned when the task is completed. Only when the running SQL statement fails to be canceled, **FAILED** is returned.
    
    Enums:
    - SUCCEED: The cancelation is successful.
    - FAILED: The cancelation fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "SUCCEED"
}
```
### Error response example (HTTP 500)

```json
{
  "message": "Cancel sql error",
  "status": "FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
