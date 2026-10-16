# CreateHotspotSessionConfig

Creates a hotspot session migration configuration.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/hotspot-session-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hotspot_exit_session_num
    required    integer    body    Number of sessions that exited from a hotspot.
  --hotspot_session_migration_enable
    required    boolean    body    Whether to enable hotspot session migration. The options are:
    **false**: disabled
    **true**: enabled
  --non_migrate_users.[N].user_id
    optional    string    body    User ID.
  --non_migrate_users.[N].user_name
    optional    string    body    Username.
```

## Examples

1. Run `hcloud WorkspaceApp CreateHotspotSessionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateHotspotSessionConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "hotspot_exit_session_num": 1,
    "hotspot_session_migration_enable": true,
    "non_migrate_users": [
      {
        "user_id": "value",
        "user_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateHotspotSessionConfig --cli-profile=profileName --cli-jsonInput=request.json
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
  non_migrate_users.[N].user_id
    string    User ID.
  non_migrate_users.[N].user_name
    string    Username.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hotspot_exit_session_num": 2,
  "hotspot_session_migration_enable": true,
  "non_migrate_users": [
    {
      "user_id": "da16f9b8btest029cc171a4f7286353",
      "user_name": "test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
