# CancelSql

This API is used to cancel the execution task of a SQL statement in the MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/sql-execution/{{sql_id}}/cancel`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
