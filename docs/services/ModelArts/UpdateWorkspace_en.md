# UpdateWorkspace

This API is used to modify a workspace.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
  --auth_type
    optional    string    body    Authorization type. The value can be **PUBLIC**, **PRIVATE**, or **INTERNAL**. The default value is **PUBLIC**.
    - **PUBLIC**: accessible to tenants
    - **PRIVATE**: accessible only to the creator and primary account
    - **INTERNAL**: accessible to the creator, primary account, and specified IAM users. This parameter must be used together with **grants**.
  --description
    optional    string    body    Workspace description. By default, this parameter is left blank. Enter 0 to 256 characters.
  --grants.[N].user_id
    optional    string    body    IAM user ID. Either this parameter or **user_name** must be configured. If both of them are available, **user_id** will be used preferentially.
  --grants.[N].user_name
    optional    string    body    IAM username. Either this parameter or **user_id** must be set.
  --grants.[N].user_type
    optional    string    body    **Definition**
    Authorized user type.
    **Constraints**
    This parameter is mandatory for federated users or agency users.
    **Range**
    **IAM**: IAM user
    **FEDERATE**: federated user
    **AGENCY**: agency user
    **Default value**
    **IAM**
  --name
    optional    string    body    Workspace name The value contains 4 to 64 characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_). (tag:hc,hk) In addition, default is the default workspace name reserved by the system. You cannot create a workspace named default.
```

## Examples

1. Run `hcloud ModelArts UpdateWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateWorkspace --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_type": "value",
    "description": "value",
    "grants": [
      {
        "user_id": "value",
        "user_name": "value",
        "user_type": "value"
      }
    ],
    "name": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workspace_id
    string    Workspace ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workspace_id": "***05d1a553b4e188ea878e7dcb85***"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
