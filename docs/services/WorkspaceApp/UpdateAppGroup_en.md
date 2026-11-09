# UpdateAppGroup

Modifies an application group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-groups/{{app_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
  --app_server_group_id
    optional    string    body    Application server group ID. A server group can be bound only when it is not set.
  --description
    optional    string    body    Application group description.
  --name
    optional    string    body    Application group name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-).
    2. Contains 1 to 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateAppGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateAppGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_server_group_id": "1",
    "description": "Software Development Application Group of *XXX* Company",
    "name": "Process development application group"
  },
  "path": {
    "app_group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdateAppGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "app_server_group_id": "d75cce49-413a-4102-8cfa-c4328f5cac6f",
  "authorization_type": "APP_GROUP",
  "create_at": "2023-06-06T14:14:02.246Z",
  "description": "AAAA",
  "id": "575772274859184145",
  "name": "Open Test for the API for Modifying an Application Group",
  "tenant_id": "a4da8115c9d8464ead3a38309130523f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
