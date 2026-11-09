# CreateHotspotSessionConfig

Creates a hotspot session migration configuration.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/hotspot-session-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateHotspotSessionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateHotspotSessionConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hotspot_exit_session_num": 1,
    "hotspot_session_migration_enable": false,
    "non_migrate_users": [
      {
        "user_id": "xxx-xxx",
        "user_name": "user001"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateHotspotSessionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
