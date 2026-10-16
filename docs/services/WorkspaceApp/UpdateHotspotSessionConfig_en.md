# UpdateHotspotSessionConfig

Updates hot session migration configurations.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/hotspot-session-config/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    ID of a hotspot session migration configuration.
  --hotspot_exit_session_num
    required    integer    body    Number of sessions that exited from a hotspot.
  --hotspot_session_migration_enable
    required    boolean    body    Whether to enable hotspot session migration. The options are:
    **false**: disabled
    **true**: enabled
```

## Examples

```bash
hcloud WorkspaceApp UpdateHotspotSessionConfig --cli-profile=profileName --project_id=value --config_id=value --hotspot_exit_session_num=1 --hotspot_session_migration_enable=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique ID.
  hotspot_session_migration_enable
    boolean    Whether to enable hotspot session migration. The options are:
    **false**: disabled
    **true**: enabled
  hotspot_exit_session_num
    integer    Number of sessions that exited from a hotspot.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hotspot_exit_session_num": 4,
  "hotspot_session_migration_enable": true,
  "id": "895110260098859001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
