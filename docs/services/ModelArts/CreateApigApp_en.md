# CreateApigApp

This API is used to create API Gateway applications (apps for short). Each user can create a maximum of five apps. You can apply for increasing the quota as required.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-auth/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    body    App name.
  --app_remark
    optional    string    body    App remarks.
  --workspace_id
    optional    string    body    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts CreateApigApp --cli-profile=profileName --project_id=value --app_name=value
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
    "app_id": "logic-app-7ded3898-8306-49ee-a1df-2708f9aac83a",
    "app_key": "9cdbfd0b65364fbe8b1c6cf29255a46f",
    "app_name": "app_c8ae",
    "app_secret": "c736b99bdc33403ab0652bf91c00e99e",
    "app_type": "DEDICATE_APIG",
    "bounded_api_count": 0,
    "created_at": 1703162733450,
    "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
    "updated_at": 1703162733450,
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
