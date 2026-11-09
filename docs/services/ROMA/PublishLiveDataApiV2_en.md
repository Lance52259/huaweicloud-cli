# PublishLiveDataApiV2

This API is used to deploy a backend API in an instance.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/deploy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --ld_api_id
    required    string    path    Backend API ID.
  --auth_type
    optional    string    body    Authentication mode. The site does not support IAM authentication.
     - NONE
     - APP
     - IAM
     - AUTHORIZER
  --authorizer_id
    optional    string    body    Custom authorizer ID.
    
     This parameter is mandatory only if the auth_type is set to AUTHORIZER.
  --backend_timeout
    optional    integer    body    Timeout.
  --cors
    optional    boolean    body    Whether CORS is supported.
     - TRUE: supported
     - FALSE: not supported
  --deploy_front_api
    optional    boolean    body    Whether the backend is automatically published as a frontend API.
     - true: The frontend API is automatically created and published after the backend is deployed.
     - false: No frontend API is created after the backend is deployed.
  --env_id
    optional    string    body    ID of the deployed environment.
  --group_id
    optional    string    body    ID of the deployed frontend API group.
  --method
    optional    string    body    Request method.
  --path
    optional    string    body    Request path.
  --protocol
    optional    string    body    Request protocol.
  --retry_count
    optional    string    body    Number of retry times for the ROMA Connect APIC to request the backend service. The default value is -1. The value ranges from -1 to 10.
  --roma_app_id
    optional    string    body    ID of the application to which the API deployed on the frontend belongs, which must be the same as the ID of the application to which the backend belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA PublishLiveDataApiV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA PublishLiveDataApiV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_type": "string",
    "authorizer_id": "string",
    "backend_timeout": 0,
    "cors": true,
    "deploy_front_api": true,
    "env_id": "string",
    "group_id": "string",
    "method": "string",
    "path": "string",
    "protocol": "HTTPS",
    "retry_count": "1",
    "roma_app_id": "string"
  },
  "path": {
    "instance_id": "value",
    "ld_api_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA PublishLiveDataApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_definition.api_signature_id
    string    ID of the signature key bound to the API for signature authentication
  api_definition.content_type
    string    Type of the returned backend API.
  api_definition.description
    string    Backend API description, which cannot contain < and >.
  api_definition.method
    string    Backend API request method, which can be GET, PUT, POST, or DELETE.
  api_definition.name
    string    Backend API name. The regular expression is ([a-zA-Z]|[\u4e00-\u9fa5])([a-zA-Z0-9_]|[\u4e00-\u9fa5]){2,63}.
  api_definition.parameters.[N].default
    string    Default value.
  api_definition.parameters.[N].description
    string    Parameter description, which cannot contain < and >.
  api_definition.parameters.[N].in
    string    Parameter location.
  api_definition.parameters.[N].name
    string    Parameter name.
     - If the parameter is located in Headers or Parameters, the value can contain letters, digits, periods (.), hyphens (-), and underscores (_), and must start with a letter. The value is case-insensitive.
     - If the parameter is located in Body, it is named application/json, application/xml, or application/text. However, the key-value pair in Body is used as the parameter name and parameter value. For example, if the parameter name is application/json and the parameter value is {\"table\":\"apic01\",\"id\":\"1\"}, the backend uses table:apic01 and id:1 as input parameters.
     - Note: The parameter name must be unique. Otherwise, the parameters will be overwritten. When the parameters in Headers and Parameters are duplicate, the parameters will be overwritten. When the key-value pairs in Parameters and Body are duplicate, the parameters will be overwritten.
  api_definition.parameters.[N].required
    boolean    Whether the parameter is mandatory. true: The parameter is mandatory. false: The parameter is optional.
  api_definition.path
    string    Backend API request path. The regular expression is (\/)|((\/[\.a-zA-Z0-9_-]+)+\/?), and the maximum length is 256 characters.
  api_definition.return_format
    boolean    Indicates whether to format the API response information.
    
     true: The response information is formatted.
    
     false: The response information is not formatted.
  api_definition.roma_app_id
    string    ID of the integration application to which the backend API belongs.
  api_definition.version
    string    Backend API version, which contains 2 to 16 characters excluding < and >.
  api_definition.created_time
    string    Time when the backend API was created.
  api_definition.id
    string    Backend API ID.
  api_definition.instance
    string    Backend API owner.
  api_definition.modified_time
    string    Time when the backend API was modified.
  api_definition.roma_app_name
    string    Name of the integration application to which the backend API belongs.
  api_definition.scripts.[N]
    array<string>    Backend API script information.
  api_definition.status
    integer    Backend API status.
  api_definition.type
    string    Backend API type.
  api_id
    string    ID of the deployed frontend API.
  deploy_time
    string    Deployment time.
  env_id
    string    ID of the deployed environment.
  group_id
    string    ID of the deployed frontend API group.
  id
    string    Deployment ID.
  ld_api_id
    string    ID of the deployed backend API.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_definition": {
    "content_type": "json",
    "created_time": "2020-09-18T09:25:59Z",
    "description": "",
    "id": "bd42841c20184da6bbf457c6d8a06e37",
    "instance": "f0fa1789-3b76-433b-a787-9892951c620e",
    "method": "GET",
    "modified_time": "2020-09-19T06:29:35Z",
    "name": "livedata_api_demo",
    "parameters": [],
    "path": "/test/function",
    "return_format": false,
    "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
    "roma_app_name": "app-demo",
    "scripts": [
      {
        "content": "ZnVuY3Rpb24gZXhlY3V0ZShkYXRhKSB7CiAgICByZXR1cm4gIkhlbGxvIHdvcmxkISIKfQ==",
        "created_time": "2020-09-19T06:29:35Z",
        "modified_time": "2020-09-19T06:29:35Z",
        "object_name": "fun",
        "type": "SQL"
      }
    ],
    "status": 4,
    "type": "function",
    "version": "1.0.1"
  },
  "api_id": "1d0432f1a82a49d08b9308ae7bd96ca6",
  "deploy_time": "2020-09-19T06:58:13Z",
  "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "group_id": "01ce7564a2544713b80c7c08eb85f5d0",
  "id": "5e19590f54444d8a9b8fe698ce26e9fe",
  "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:auth_type. Please refer to the support documentation"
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
  "error_code": "APIG.3084",
  "error_msg": "The livedata API does not exist, id: bd42841c20184da6bbf457c6d8a06e37"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "APIG.3479",
  "error_msg": "the roma app used for deploy must be the same as the roma app of the ld api"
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
