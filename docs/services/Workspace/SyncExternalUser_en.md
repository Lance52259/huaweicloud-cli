# SyncExternalUser

Synchronizes domain controller users or user groups.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/{{project_id}}/domains/sync-external-user`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_config_id
    required    string    query    Authentication configuration ID.
  --domain_id
    required    string    query    Domain controller ID.
  --enterprise_id
    optional    string    query    ID of the enterprise project to which the users to be synchronized belongs.
```

## Examples

```bash
hcloud Workspace SyncExternalUser --cli-profile=profileName --project_id=value --auth_config_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    ID of the task for synchronizing users (or groups).
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "c619693f-6954-4f85-875a-28b51d759f17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
