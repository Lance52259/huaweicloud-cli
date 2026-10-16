# CancelShareNew

Cancel shared connections

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/connections/cancel-share`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --shared_conn_id
    optional    string    body    Shared connection id
  --users.[N].user_id
    optional    string    body    User ID
  --users.[N].user_name
    optional    string    body    User name
```

## Examples

```bash
hcloud DAS CancelShareNew --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    boolean    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
