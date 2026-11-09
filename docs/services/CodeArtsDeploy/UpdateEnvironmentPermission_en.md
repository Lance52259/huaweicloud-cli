# UpdateEnvironmentPermission

This API is used to edit the environment permission.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v2/applications/{{application_id}}/environments/{{environment_id}}/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
  --permission_name
    optional    string    body    Permission name: can_view, can_edit, can_delete, can_deploy, and can_manage.
  --permission_value
    optional    boolean    body    true: Authorized. false: Not authorized.
  --role_id
    optional    string    body    Role ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateEnvironmentPermission --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateEnvironmentPermission --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "permission_name": "can_edit",
    "permission_value": true,
    "role_id": "fb3ecb58-9e5e-4181-a77e-4278a86c4db8"
  },
  "path": {
    "application_id": "value",
    "environment_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy UpdateEnvironmentPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.id
    integer    Permission ID
  result.role_id
    string    Role ID
  result.devuc_role_id_list.[N]
    array<string>    Role ID list
  result.role_type
    string    Role type. environment-creator: Environment creator. project: Project administrator. template-customized-inst: System roles. template-project-customized and project-customized: Custom roles.
  result.name
    string    Role name
  result.region
    string    Region information
  result.environment_id
    string    Environment ID
  result.can_view
    boolean    Whether you have the view permission
  result.can_edit
    boolean    Whether you have the edit permission
  result.can_delete
    boolean    Whether you have the delete permission
  result.can_deploy
    boolean    Whether you have the deploy permission
  result.can_manage
    boolean    Whether you can manage permissions
  result.create_time
    string    Creation time
  result.update_time
    string    Modification time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "can_delete": true,
    "can_deploy": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": null,
    "devuc_role_id_list": null,
    "environment_id": "be3e9690d6f64b23b54e79cd02c4b156",
    "id": null,
    "name": null,
    "region": "region",
    "role_id": "0",
    "role_type": "environment-creator",
    "update_time": null
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
