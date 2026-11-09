# ListLiveDataApiDeploymentHistoryV2

This API is used to query the deployment records of a backend API in an instance.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/deploy`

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
hcloud ROMA ListLiveDataApiDeploymentHistoryV2 --cli-profile=profileName --project_id=value --instance_id=value --ld_api_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  histories.[N].api_definition.api_signature_id
    string    ID of the signature key bound to the API for signature authentication
  histories.[N].api_definition.content_type
    string    Type of the returned backend API.
  histories.[N].api_definition.description
    string    Backend API description, which cannot contain < and >.
  histories.[N].api_definition.method
    string    Backend API request method, which can be GET, PUT, POST, or DELETE.
  histories.[N].api_definition.name
    string    Backend API name. The regular expression is ([a-zA-Z]|[\u4e00-\u9fa5])([a-zA-Z0-9_]|[\u4e00-\u9fa5]){2,63}.
  histories.[N].api_definition.parameters.[N].default
    string    Default value.
  histories.[N].api_definition.parameters.[N].description
    string    Parameter description, which cannot contain < and >.
  histories.[N].api_definition.parameters.[N].in
    string    Parameter location.
  histories.[N].api_definition.parameters.[N].name
    string    Parameter name.
     - If the parameter is located in Headers or Parameters, the value can contain letters, digits, periods (.), hyphens (-), and underscores (_), and must start with a letter. The value is case-insensitive.
     - If the parameter is located in Body, it is named application/json, application/xml, or application/text. However, the key-value pair in Body is used as the parameter name and parameter value. For example, if the parameter name is application/json and the parameter value is {\"table\":\"apic01\",\"id\":\"1\"}, the backend uses table:apic01 and id:1 as input parameters.
     - Note: The parameter name must be unique. Otherwise, the parameters will be overwritten. When the parameters in Headers and Parameters are duplicate, the parameters will be overwritten. When the key-value pairs in Parameters and Body are duplicate, the parameters will be overwritten.
  histories.[N].api_definition.parameters.[N].required
    boolean    Whether the parameter is mandatory. true: The parameter is mandatory. false: The parameter is optional.
  histories.[N].api_definition.path
    string    Backend API request path. The regular expression is (\/)|((\/[\.a-zA-Z0-9_-]+)+\/?), and the maximum length is 256 characters.
  histories.[N].api_definition.return_format
    boolean    Indicates whether to format the API response information.
    
     true: The response information is formatted.
    
     false: The response information is not formatted.
  histories.[N].api_definition.roma_app_id
    string    ID of the integration application to which the backend API belongs.
  histories.[N].api_definition.version
    string    Backend API version, which contains 2 to 16 characters excluding < and >.
  histories.[N].api_definition.created_time
    string    Time when the backend API was created.
  histories.[N].api_definition.id
    string    Backend API ID.
  histories.[N].api_definition.instance
    string    Backend API owner.
  histories.[N].api_definition.modified_time
    string    Time when the backend API was modified.
  histories.[N].api_definition.roma_app_name
    string    Name of the integration application to which the backend API belongs.
  histories.[N].api_definition.scripts.[N]
    array<string>    Backend API script information.
  histories.[N].api_definition.status
    integer    Backend API status.
  histories.[N].api_definition.type
    string    Backend API type.
  histories.[N].api_id
    string    ID of the deployed frontend API.
  histories.[N].deploy_time
    string    Deployment time.
  histories.[N].env_id
    string    ID of the deployed environment.
  histories.[N].group_id
    string    ID of the deployed frontend API group.
  histories.[N].id
    string    Deployment ID.
  histories.[N].ld_api_id
    string    ID of the deployed backend API.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": {
    "api_id": "1d0432f1a82a49d08b9308ae7bd96ca6",
    "deploy_time": "2020-09-28T11:01:09Z",
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "group_id": "01ce7564a2544713b80c7c08eb85f5d0",
    "id": "abbe44b56eda428d84172343674c9cd6",
    "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37"
  }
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
