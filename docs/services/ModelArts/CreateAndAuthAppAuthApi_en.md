# CreateAndAuthAppAuthApi

This API is used to register an API and authorize the API to an App. Only Huawei Cloud users who have the permission to update the service can call this API.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/services/{{service_id}}/app-auth-api`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID, which can be obtained by querying services
  --apps.[N].app_id
    optional    string    body    App ID, which can be obtained by querying apps
  --workspace_id
    optional    string    body    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts CreateAndAuthAppAuthApi --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api.api_id
    string    API ID
  api.api_method
    string    Request method, which can be **GET**, **POST**, **PUT**, **DELETE**, **HEAD**, **PATCH**, **OPTIONS**, or **ANY**. **ANY** is the default value.
  api.api_name
    string    API name
  api.api_remark
    string    API description. The value contains a maximum of 255 characters.
  api.auth_type
    string    API authentication mode. The options are: Enums:
    - **NONE**: no authentication
    - **APP**: App authentication
    - **IAM**: IAM authentication
  api.predict_url
    string    Prediction URL
  api.service_id
    string    Service ID
  api.service_name
    string    Service name
  api.support_app_code
    boolean    Whether to support the App code
  auth_result.[N].api_id
    string    API ID
  auth_result.[N].app_id
    string    App ID, which can be obtained by querying apps
  auth_result.[N].auth_id
    string    Authorization ID, which is empty if the authorization fails
  auth_result.[N].reason
    string    Authorization or authorization cancellation failure reason, which is empty if the authorization is successful
  auth_result.[N].success
    boolean    Whether authorization or authorization cancellation is successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api": {
    "api_id": "b9c78dbb50d04230aab90e35e141fccf",
    "api_method": "ANY",
    "api_name": "infer_456963f1737c4de08bee5b4f6f3a8fa3",
    "predict_url": "https://d566c7efafe04a26a83d3a8475602ee3.apig.xxxxxx.com/v1/infers/456963f1-737c-4de0-8bee-5b4f6f3a8fa3",
    "service_id": "456963f1-737c-4de0-8bee-5b4f6f3a8fa3",
    "service_name": "service-129c-test",
    "support_app_code": true
  },
  "auth_result": [
    {
      "api_id": "b9c78dbb50d04230aab90e35e141fccf",
      "app_id": "e2fb64be3be9418bb0f570c60f0ed93f",
      "success": true
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
