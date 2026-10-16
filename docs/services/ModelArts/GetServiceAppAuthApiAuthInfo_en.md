# GetServiceAppAuthApiAuthInfo

This API is used to query information about APIs and apps authorized by a service.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/api-auths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts GetServiceAppAuthApiAuthInfo --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable_app_auth
    boolean    Indicates whether the app has been authorized.
  app_auth_api.api_id
    string    API ID
  app_auth_api.authed_apps.[N].app_codes.[N]
    array<string>    App code list. When **app_type** is **APIC**, this parameter is left blank.
  app_auth_api.authed_apps.[N].app_id
    string    App ID
  app_auth_api.authed_apps.[N].app_key
    string    App key
  app_auth_api.authed_apps.[N].app_name
    string    App name
  app_auth_api.authed_apps.[N].app_remark
    string    App description, which is left blank by default. The value contains a maximum of 200 characters.
  app_auth_api.authed_apps.[N].app_secret
    string    App secret key
  app_auth_api.authed_apps.[N].app_type
    string    App type. Enums:
    - **APIC**: This App is registered with the ROMA Connect gateway.
    - **APIG**: This App is registered with the shared API gateway.
    - **DEDICATE_APIG**: This App is registered with the dedicated API gateway.
  app_auth_api.authed_apps.[N].bounded_api_count
    integer    Number of APIs bound to the app
  app_auth_api.authed_apps.[N].created_at
    integer    Time when an app is created
  app_auth_api.authed_apps.[N].project_id
    string    Project ID
  app_auth_api.authed_apps.[N].updated_at
    integer    App update time
  app_auth_api.authed_apps.[N].user_id
    string    ID of the user who creates the app
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_auth_api": {
    "api_id": "string",
    "authed_apps": [
      {
        "app_codes": [
          "1f5f6cb703864cc580d1ba2cdfd77a271a74eee8e5a242e8b5adc009f77a8b2a"
        ],
        "app_id": "54d9104db9e7418f9138980da63a857f",
        "app_key": "151f1f4dfb20445b97326bde3db0c515",
        "app_name": "app_for_9332aab245ea4d56871e75d6966aa274",
        "app_remark": "app for user op_svc_modelarts_container0",
        "app_secret": "0080fa74e6214d0c8d1b2cb01d9d7708",
        "app_type": "APIG",
        "bounded_api_count": 0,
        "created_at": 1574946998167,
        "project_id": "string",
        "updated_at": 1574946998167,
        "user_id": "9332aab245ea4d56871e75d6966aa274"
      }
    ]
  },
  "enable_app_auth": true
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
