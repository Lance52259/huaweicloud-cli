# ResettingAppSecretV2

This API is used to reset the AppSecret of an app.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/secret/{{app_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    App ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --app_secret
    optional    string    body    Secret, which can contain 8 to 128 characters, starting with a letter or digit. Only letters, digits, and special characters (_-!@#$%). To define an AppSecret, first enable the app_secret parameter.
```

## Examples

```bash
hcloud APIG ResettingAppSecretV2/v2 --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID.
  name
    string    Name.
  remark
    string    Description.
  app_key
    string    Key of an app credential.
  app_secret
    string    AppSecret.
  app_type
    string    App type.
    - apig: APIG credential
    
    The default value is apig. Other types are not supported currently.
  creator
    string    Creator of the app.
    - USER: The app is created by an API user.
    - MARKET: The app is allocated by KooGallery.
    
    The value MARKET is currently not supported.
  register_time
    string    Registration time.
  related_domain_id
    string    Domain ID related with the app.
  related_project_id
    string    Project ID related with the app.
  roma_app_type
    string    ROMA application type.
    - subscription: subscription application
    - integration: integration application
    
    Currently, this parameter is not supported.
  status
    integer    Status.
      - 1: valid
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_key": "ee8f878c252747028f07eb116c2cd91b",
  "app_secret": "1ff************9a4",
  "app_type": "apig",
  "creator": "USER",
  "id": "356de8eb7a8742168586e5daf5339965",
  "name": "app_demo",
  "register_time": "2020-08-03T13:09:13Z",
  "related_domain_id": "123de8eb7a8742168586e5daf5339965",
  "related_project_id": "567de8eb7a8742168586e5daf5339965",
  "remark": "Demo app",
  "status": 1,
  "update_time": "2020-08-03T14:12:43.038171689Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3002",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
