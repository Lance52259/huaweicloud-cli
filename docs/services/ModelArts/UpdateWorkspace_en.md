# UpdateWorkspace

This API is used to modify a workspace.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateWorkspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_type": "internal",
    "description": "It's a test project",
    "grants": [
      {
        "user_id": "string",
        "user_name": "string",
        "user_type": "string"
      }
    ],
    "name": "test-workspace"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
