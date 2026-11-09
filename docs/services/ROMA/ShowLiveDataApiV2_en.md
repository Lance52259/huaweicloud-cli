# ShowLiveDataApiV2

This API is used to query details of a backend API.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}`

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
```

## Examples

```bash
hcloud ROMA ShowLiveDataApiV2 --cli-profile=profileName --project_id=value --instance_id=value --ld_api_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_signature_id
    string    ID of the signature key bound to the API for signature authentication
  content_type
    string    Type of the returned backend API.
  description
    string    Backend API description, which cannot contain < and >.
  method
    string    Backend API request method, which can be GET, PUT, POST, or DELETE.
  name
    string    Backend API name. The regular expression is ([a-zA-Z]|[\u4e00-\u9fa5])([a-zA-Z0-9_]|[\u4e00-\u9fa5]){2,63}.
  parameters.[N].default
    string    Default value.
  parameters.[N].description
    string    Parameter description, which cannot contain < and >.
  parameters.[N].in
    string    Parameter location.
  parameters.[N].name
    string    Parameter name.
     - If the parameter is located in Headers or Parameters, the value can contain letters, digits, periods (.), hyphens (-), and underscores (_), and must start with a letter. The value is case-insensitive.
     - If the parameter is located in Body, it is named application/json, application/xml, or application/text. However, the key-value pair in Body is used as the parameter name and parameter value. For example, if the parameter name is application/json and the parameter value is {\"table\":\"apic01\",\"id\":\"1\"}, the backend uses table:apic01 and id:1 as input parameters.
     - Note: The parameter name must be unique. Otherwise, the parameters will be overwritten. When the parameters in Headers and Parameters are duplicate, the parameters will be overwritten. When the key-value pairs in Parameters and Body are duplicate, the parameters will be overwritten.
  parameters.[N].required
    boolean    Whether the parameter is mandatory. true: The parameter is mandatory. false: The parameter is optional.
  path
    string    Backend API request path. The regular expression is (\/)|((\/[\.a-zA-Z0-9_-]+)+\/?), and the maximum length is 256 characters.
  return_format
    boolean    Indicates whether to format the API response information.
    
     true: The response information is formatted.
    
     false: The response information is not formatted.
  roma_app_id
    string    ID of the integration application to which the backend API belongs.
  version
    string    Backend API version, which contains 2 to 16 characters excluding < and >.
  created_time
    string    Time when the backend API was created.
  id
    string    Backend API ID.
  instance
    string    Backend API owner.
  modified_time
    string    Time when the backend API was modified.
  roma_app_name
    string    Name of the integration application to which the backend API belongs.
  scripts.[N]
    array<string>    Backend API script information.
  status
    integer    Backend API status.
  type
    string    Backend API type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content_type": "json",
  "created_time": "2020-09-18T09:25:59Z",
  "description": "",
  "id": "bd42841c20184da6bbf457c6d8a06e37",
  "instance": "f0fa1789-3b76-433b-a787-9892951c620e",
  "method": "GET",
  "modified_time": "2020-09-18T09:25:59Z",
  "name": "livedata_api_demo",
  "parameters": [],
  "path": "/test/function",
  "return_format": false,
  "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "scripts": [],
  "status": 1,
  "type": "",
  "version": "1.0.1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
