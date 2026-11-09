# CreateAppAuthApi

An API is created, but the API is not authorized to the app.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-auth/{{service_id}}/apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    ID of the service to which the API belongs
  --api_method
    optional    string    body    Request method, which can be **GET**, **POST**, **PUT**, **DELETE**, **HEAD**, **PATCH**, **OPTIONS**, or **ANY**. **ANY** is the default value.
  --api_name
    optional    string    body    API name
  --api_path
    optional    string    body    Path of the API. with a maximum of 255 characters.
  --api_remark
    optional    string    body    API description, with a maximum of 255 characters.
  --api_url
    optional    string    body    URL of the API. with a maximum of 255 characters.
  --auth_type
    optional    string    body    API authentication mode.
    Options:
    - NONE
    - APP
    - IAM
  --support_app_code
    optional    boolean    body    Whether to support the App code
  --workspace_id
    optional    string    body    Workspace ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateAppAuthApi --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateAppAuthApi --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_method": "GET",
    "api_name": "string",
    "api_path": "string",
    "api_remark": "string",
    "api_url": "string",
    "auth_type": "NONE",
    "support_app_code": true,
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateAppAuthApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api": {
    "api_id": "7e0d272df0e94297b7d4046bada3f158",
    "api_method": "ANY",
    "api_name": "infer_ae20fc9fb37c48c28ebc3f3a638c9f48",
    "api_remark": "test",
    "auth_type": "APP",
    "predict_url": "https://b86b2d069324491fbd66940e4533b45c.apig.xxxxxx.com/v1/infers/ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
    "service_id": "ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
    "service_name": "service-3c02",
    "support_app_code": true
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
