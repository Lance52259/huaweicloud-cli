# DeleteApigAppCode

This API is used to delete a specified app code of an API Gateway app. Only the user who creates the app can delete it, and only apps of the shared or dedicated API Gateway can have app codes.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/app-auth/apps/{{app_id}}/app-code/{{app_code}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_code
    required    string    path    App code to be deleted
  --app_id
    required    string    path    App ID, which can be obtained by calling the API for obtaining the App list.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts DeleteApigAppCode --cli-profile=profileName --project_id=value --app_code=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app.app_codes.[N]
    array<string>    App code list. When **app_type** is **APIC**, this parameter is left blank.
  app.app_id
    string    App ID
  app.app_key
    string    App key
  app.app_name
    string    App name
  app.app_remark
    string    App description, which is left blank by default. The value contains a maximum of 200 characters.
  app.app_secret
    string    App secret key
  app.app_type
    string    App type. Enums:
    - **APIC**: This App is registered with the ROMA Connect gateway.
    - **APIG**: This App is registered with the shared API gateway.
    - **DEDICATE_APIG**: This App is registered with the dedicated API gateway.
  app.bounded_api_count
    integer    Number of APIs bound to the app
  app.created_at
    integer    Time when an app is created
  app.project_id
    string    Project ID
  app.updated_at
    integer    App update time
  app.user_id
    string    ID of the user who creates the app
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app": {
    "app_codes": [],
    "app_id": "f29eddd1443e4dceb76898f881c07a4d",
    "app_key": "bcb835430eab4c72bd45e2315d98fdb9",
    "app_name": "app_xq0XT",
    "app_remark": "autotest",
    "app_secret": "80dc4ab97b34456fbf73a04e83164a1b",
    "app_type": "APIG",
    "bounded_api_count": 0,
    "created_at": 1698745606957,
    "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
    "updated_at": 1703162934072,
    "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
