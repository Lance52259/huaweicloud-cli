# UpdateGatewayResponseTypeV2

This API is used to modify the response of an error type defined for an API group.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/gateway-responses/{{response_id}}/{{response_type}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    API group ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --response_id
    required    string    path    Response ID.
  --response_type
    required    string    path    Error type.
    - **AUTH_FAILURE**: IAM or app authentication failed.
    - **AUTH_HEADER_MISSING**: The identity source is missing.
    - **AUTHORIZER_FAILURE**: Custom authentication failed.
    - **AUTHORIZER_CONF_FAILURE**: A custom authorizer error has occurred. For example, communication failed or an error response was returned.
    - **AUTHORIZER_IDENTITIES_FAILURE**: The identity source of the frontend custom authorizer is missing or invalid.
    - **BACKEND_UNAVAILABLE**: The backend is unavailable due to communication error.
    - **BACKEND_TIMEOUT**: Communication with the backend timed out.
    - **THROTTLED**: The request was rejected due to throttling.
    - **UNAUTHORIZED**: The credential you use is not authorized to call the API.
    - **ACCESS_DENIED**: Access denied. For example, the access control policy is triggered or an attack is detected.
    - **NOT_FOUND**: No API is matched.
    - **REQUEST_PARAMETERS_FAILURE**: Invalid request parameter or unsupported HTTP method.
    - **DEFAULT_4XX**: Another 4XX error occurred.
    - **DEFAULT_5XX**: Another 5XX error occurred.
    - **THIRD_AUTH_FAILURE**: Third-party authentication failed.
    - **THIRD_AUTH_IDENTITIES_FAILURE**: The identity source of the third-party authorizer is missing or invalid.
    - **THIRD_AUTH_CONF_FAILURE**: A third-party authorizer error has occurred. For example, communication failed or an error response was returned.
    - **OIDC_AUTH_TOKEN_VERIFY_FAIL**: OIDC authentication token verification failed.
    - **OIDC_AUTH_GET_DISCOVERY_ERROR**: Information fails to be obtained from the configured discovery during OIDC authentication.
    - **OIDC_AUTH_CODE_FLOW_FAIL**: The authorization code process failed during OIDC authentication.
    - **JWT_AUTH_FAILURE**: JWT authentication token verification failed.
    - **ORCHESTRATION_PARAMETER_NOT_FOUND**: Parameter orchestration failed. No input parameter is found in the request.
    - **ORCHESTRATION_FAILURE**: Parameter orchestration failed. No orchestration rule to match.
  --body
    optional    string    body    Response body template.
  --headers.[N].key
    optional    string    body    Key of the custom group response header, which can contain 1 to 128 characters of letters, digits, and hyphens (-).
  --headers.[N].value
    optional    string    body    Value of the custom group response header, which is a string of 1 to 1,024 characters.
  --status
    optional    integer    body    HTTP status code of the response. The value ranges from 200 to 599, but cannot be 444.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateGatewayResponseTypeV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateGatewayResponseTypeV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "body": "string",
    "headers": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "status": 0
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value",
    "response_id": "value",
    "response_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateGatewayResponseTypeV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  {*}.body
    string    Response body template.
  {*}.headers.[N].key
    string    Key of the custom group response header, which can contain 1 to 128 characters of letters, digits, and hyphens (-).
  {*}.headers.[N].value
    string    Value of the custom group response header, which is a string of 1 to 1,024 characters.
  {*}.status
    integer    HTTP status code of the response. The value ranges from 200 to 599, but cannot be 444.
  {*}.default
    boolean    Indicates whether the response is the default response.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ACCESS_DENIED": {
    "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
    "default": true,
    "status": 403
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:group_id. Please refer to the support documentation"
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
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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
