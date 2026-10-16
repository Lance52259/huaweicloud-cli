# DeleteHostFromEnvironment

Deleting a Host From Environment.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v1/applications/{{application_id}}/environments/{{environment_id}}/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
  --host_id
    required    string    path    Host ID
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteHostFromEnvironment --cli-profile=profileName --application_id=value --environment_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result
    string    Environment id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "c5fa45c92c0849229d003d98f52617eb",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
