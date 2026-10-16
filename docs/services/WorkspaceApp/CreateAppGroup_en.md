# CreateAppGroup

Creates an application group.
> - Different applications are installed on an application server. These applications can form different application groups for centralized management and maintenance and be published to users or user groups.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Application group name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-).
    2. Contains 1 to 64 characters.
  --app_server_group_id
    optional    string    body    Application server group ID.
  --app_type
    optional    string    body    Server Group Application Type
    * `SESSION_DESKTOP_APP` - Session desktop app
    * `COMMON_APP` - Common app.
  --authorization_type
    optional    string    body    Authorization type.
    - **APP** (not supported): Application-based authorization.
    - **APP_GROUP** (default): Application group-based authorization.
  --description
    optional    string    body    Application group description.
```

## Examples

1. Run `hcloud WorkspaceApp CreateAppGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateAppGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_server_group_id": "value",
    "app_type": "value",
    "authorization_type": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateAppGroup --cli-profile=profileName --cli-jsonInput=request.json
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_server_group_id": "",
  "authorization_type": "APP_GROUP",
  "create_at": "2023-06-06T14:13:58.671Z",
  "description": "Open test for APIs.",
  "id": "575772274859184144",
  "name": "Open Test for the API for Creating an Application Group",
  "tenant_id": "a4da8115c9d8464ead3a38309130523f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
