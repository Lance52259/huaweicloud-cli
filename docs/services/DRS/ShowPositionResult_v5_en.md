# ShowPositionResult

This API is used to obtain the result for querying the database position.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/db-position`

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
    required    string    query    ID of the result for collecting database position information, which is returned by the API for collecting database position information.
```

## Examples

```bash
hcloud DRS ShowPositionResult/v5 --cli-profile=profileName --project_id=value --job_id=value --query_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
  position
    string    Position information.
  status
    string    Query status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "position": "mysql-bin.000277:805"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10030014",
  "error_msg": "Firstly, please the query object info."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
