# ShowAppGroupDetail

Queries application group details.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-groups/{{app_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
```

## Examples

```bash
hcloud WorkspaceApp ShowAppGroupDetail --cli-profile=profileName --project_id=value --app_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application group ID.
  name
    string    Application group name.
  app_server_group_id
    string    Application server group ID.
  app_server_group_name
    string    Application server group name.
  description
    string    Application group description.
  authorization_type
    string    Authorization type.
    - **APP** (not supported): Application-based authorization.
    - **APP_GROUP** (default): Application group-based authorization.
  tenant_id
    string    Tenant ID.
  app_type
    string    Server Group Application Type
    * `SESSION_DESKTOP_APP` - Session desktop app
    * `COMMON_APP` - Common app.
  create_at
    string    Publish time.
  app_count
    integer    Number of applications.
  app_server_group_name
    string    Application server group name.
  app_server_group_description
    string    Application group description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_count": 10,
  "app_server_group_description": "Application server group *XXXXX*.",
  "app_server_group_id": "1",
  "app_server_group_name": "*XXX* application server group.",
  "app_type": "SESSION_DESKTOP_APP",
  "authorization_type": "APP_GROUP",
  "create_at": "2022-03-07T10:40:43.858Z",
  "description": "Software development application group of *XXX* company.",
  "id": "1",
  "name": "Process development application group.",
  "tenant_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
