# BatchUpdateApplicationPermissions

This API is used to modify application permissions in batches.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v3/applications/permissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_ids.[N]
    required    array<string>    body    Application list
  --project_id
    required    string    body    Project ID
  --roles.[N].can_copy
    required    boolean    body    Whether you have the clone permission
  --roles.[N].can_create_env
    required    boolean    body    Whether you have the permission to create environments
  --roles.[N].can_delete
    required    boolean    body    Whether you have the delete permission
  --roles.[N].can_disable
    required    boolean    body    Whether you have the disable permission
  --roles.[N].can_execute
    required    boolean    body    Whether you have the execute permission
  --roles.[N].can_manage
    required    boolean    body    Whether you can manage permissions
  --roles.[N].can_modify
    required    boolean    body    Whether you have the edit permission
  --roles.[N].can_view
    required    boolean    body    Whether you have the view permission
  --roles.[N].dev_role_id
    required    string    body    Role ID
```

## Examples

1. Run `hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "project_id": "value",
    "roles": [
      {
        "can_copy": true,
        "can_create_env": true,
        "can_delete": true,
        "can_disable": true,
        "can_execute": true,
        "can_manage": true,
        "can_modify": true,
        "can_view": true,
        "dev_role_id": "value"
      }
    ]
  }
}
```

```bash
hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
