# ListHotspotSessionConfig

Queries hotspot session migration configurations.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/hotspot-session-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried. Range: 1 to 100.
  --offset
    optional    integer    query    Query offset
```

## Examples

```bash
hcloud WorkspaceApp ListHotspotSessionConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    string    Unique ID.
  items.[N].project_id
    string    Project ID.
  items.[N].hotspot_session_migration_enable
    boolean    Whether to enable hotspot session migration. The options are:
    **false**: disabled
    **true**: enabled
  items.[N].hotspot_exit_session_num
    integer    Number of sessions that exited from a hotspot.
  items.[N].non_migrate_users.[N].user_id
    string    User ID.
  items.[N].non_migrate_users.[N].user_name
    string    Username.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "hotspot_exit_session_num": 4,
      "hotspot_session_migration_enable": true,
      "id": "895110260098859008",
      "non_migrate_users": [
        {
          "user_id": "da16f9b8bc9444029cc171a4f7286353",
          "user_name": "test"
        }
      ],
      "project_id": "601xxxx57dfa4e90xxxxxx11c18c8"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
