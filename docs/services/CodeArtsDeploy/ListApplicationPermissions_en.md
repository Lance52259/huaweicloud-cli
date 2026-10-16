# ListApplicationPermissions

This API is used to query the instance-level or project-level permission matrix of an application. If app_id is transferred, the instance-level permission matrix is queried. If project_id is transferred while app_id is not transferred, the project-level permission matrix is queried.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v3/applications/permissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --app_id
    optional    string    query    Application ID
  --project_id
    optional    string    query    Project ID
```

## Examples

```bash
hcloud CodeArtsDeploy ListApplicationPermissions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].can_modify
    boolean    Whether you have the edit permission
  result.[N].can_delete
    boolean    Whether you have the delete permission
  result.[N].can_view
    boolean    Whether you have the view permission
  result.[N].can_execute
    boolean    Whether you have the execute permission
  result.[N].can_copy
    boolean    Whether you have the clone permission
  result.[N].can_manage
    boolean    Whether you have the manage permission, including adding, deleting, modifying, querying, executing, and modifying permissions.
  result.[N].can_create_env
    boolean    Whether you have the permission to create environments
  result.[N].can_disable
    boolean    Whether you have the disable permission
  result.[N].name
    string    Role name
  result.[N].region
    string    Region information
  result.[N].role_id
    string    Role ID
  result.[N].role_type
    string    Role type. app-creator: Application creator. project: Project administrator. template-customized-inst: System roles. template-project-customized and project-customized: Custom roles.
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "can_copy": true,
      "can_create_env": true,
      "can_delete": true,
      "can_disable": true,
      "can_execute": true,
      "can_manage": true,
      "can_modify": true,
      "can_view": true,
      "name": "App creator",
      "region": "cn-north-7",
      "role_id": "0",
      "role_type": "app-creator"
    },
    {
      "can_copy": true,
      "can_create_env": true,
      "can_delete": true,
      "can_disable": true,
      "can_execute": true,
      "can_manage": true,
      "can_modify": true,
      "can_view": true,
      "name": "Project admin",
      "region": "cn-north-7",
      "role_id": "2e510051361942a8b7ecea00144172b3",
      "role_type": "project"
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
