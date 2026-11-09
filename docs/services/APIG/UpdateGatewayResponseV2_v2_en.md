# UpdateGatewayResponseV2

This API is used to modify a response of an API group.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/gateway-responses/{{response_id}}`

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
  --name
    required    string    body    Response name. Enter 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --responses.{*}.body
    optional    string    body    Response body template.
  --responses.{*}.headers.[N].key
    optional    string    body    Key of the custom group response header, which can contain 1 to 128 characters of letters, digits, and hyphens (-).
  --responses.{*}.headers.[N].value
    optional    string    body    Value of the custom group response header, which is a string of 1 to 1,024 characters.
  --responses.{*}.status
    optional    integer    body    HTTP status code of the response. The value ranges from 200 to 599, but cannot be 444.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateGatewayResponseV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateGatewayResponseV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "string",
    "responses": {
      "{*}": {
        "body": "string",
        "headers": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "status": 0
      }
    }
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value",
    "response_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateGatewayResponseV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    string    Creation time.
  default
    boolean    Indicates whether the group response is the default response.
  id
    string    Response ID.
  name
    string    Response name.
  responses.{*}.body
    string    Response body template.
  responses.{*}.headers.[N].key
    string    Key of the custom group response header, which can contain 1 to 128 characters of letters, digits, and hyphens (-).
  responses.{*}.headers.[N].value
    string    Value of the custom group response header, which is a string of 1 to 1,024 characters.
  responses.{*}.status
    integer    HTTP status code of the response. The value ranges from 200 to 599, but cannot be 444.
  responses.{*}.default
    boolean    Indicates whether the response is the default response.
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2020-08-12T06:52:02Z",
  "default": false,
  "id": "e839b367e10f4ab19d1c5008e476b83a",
  "name": "response_demo",
  "responses": {
    "ACCESS_DENIED": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 403
    },
    "AUTHORIZER_CONF_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 500
    },
    "AUTHORIZER_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 500
    },
    "AUTHORIZER_IDENTITIES_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "AUTH_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "AUTH_HEADER_MISSING": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "BACKEND_TIMEOUT": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 504
    },
    "BACKEND_UNAVAILABLE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 502
    },
    "DEFAULT_4XX": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true
    },
    "DEFAULT_5XX": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true
    },
    "JWT_AUTH_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "NOT_FOUND": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 404
    },
    "OIDC_AUTH_CODE_FLOW_FAIL": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "OIDC_AUTH_GET_DISCOVERY_ERROR": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 400
    },
    "OIDC_AUTH_TOKEN_VERIFY_FAIL": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "REQUEST_PARAMETERS_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 400
    },
    "THIRD_AUTH_CONF_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 500
    },
    "THIRD_AUTH_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "THIRD_AUTH_IDENTITIES_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "THROTTLED": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 429
    },
    "UNAUTHORIZED": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    }
  },
  "update_time": "2020-08-12T15:22:21.929863859+08:00"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
