# AttachDesktopPoolUser

Binds a user to a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/attach`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --username
    required    string    body    Username.
  --domain_name
    optional    string    body    Domain name.
```

## Examples

```bash
hcloud Workspace AttachDesktopPoolUser --cli-profile=profileName --project_id=value --pool_id=value --username=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    string    **CREATING**: The desktop is being created. **WAITING**: The task is in the queue of the dynamic pool. **EXCEEDED**: The number of desktops in the static pool has reached the maximum. **ASSIGNING**: An idle desktop is being assigned. **RESETTING**: The desktop is being reset.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
