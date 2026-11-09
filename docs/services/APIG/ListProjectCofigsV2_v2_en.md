# ListProjectCofigsV2

This API is used to query the resource configurations and usage of a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/project/configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

```bash
hcloud APIG ListProjectCofigsV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  configs.[N].config_id
    string    Quota ID.
  configs.[N].config_name
    string    Quota name.
  configs.[N].config_time
    string    Time when the quota is created.
  configs.[N].config_value
    string    Quota value.
    
    It indicates the value of the quota for the current gateway.
  configs.[N].remark
    string    Quota description.
    - API_NUM_LIMIT: Maximum number of APIs you can create.
    - APP_NUM_LIMIT: Maximum number of apps you can create.
    - APIGROUP_NUM_LIMIT: Maximum number of API groups you can create.
    - ENVIRONMENT_NUM_LIMIT: Maximum number of environments you can create.
    - VARIABLE_NUM_LIMIT: Maximum number of environment variables you can create for an API group.
    - SIGN_NUM_LIMIT: Maximum number of signature keys you can create.
    - THROTTLE_NUM_LIMIT: Maximum number of request throttling policies you can create.
    - APIGROUP_DOMAIN_NUM_LIMIT: Maximum number of custom domain names you can bind to an API group.
    - API_VERSION_NUM_LIMIT: Maximum number of versions you can retain for an API.
    - VPC_NUM_LIMIT: Maximum number of VPC channels you can create.
    - VPC_INSTANCE_NUM_LIMIT: Maximum number of cloud servers you can associate with a VPC channel.
    - API_PARAM_NUM_LIMIT: Maximum number of parameters you can configure for an API.
    - API_USER_CALL_LIMIT: Maximum number of times an API can be called within a specific period.
    - ACL_NUM_LIMIT: Maximum number of access control policies you can create.
    - APP_THROTTLE_LIMIT: Maximum number of excluded apps allowed for a request throttling policy.
    - USER_THROTTLE_LIMIT: Maximum number of excluded tenants allowed for a request throttling policy.
    - API_NUM_LIMIT_PER_GROUP: Maximum number of APIs you can create for an API group.
    - API_POLICY_NUM_LIMIT: Maximum number of policy backends you can configure for an API.
    - API_CONDITION_NUM_LIMIT: Maximum number of conditions you can configure for a policy backend.
    - SL_DOMAIN_CALL_LIMIT: Maximum number of requests that can be sent to a subdomain name within a specific period.
    - ELB_SWITCH: Whether to enable ELB channels.
    - AUTHORIZER_NUM_LIMIT: Maximum number of custom authorizers you can create.
    - AUTHORIZER_IDENTITY_NUM_LIMIT: Maximum number of identity sources you can configure for a custom authorizer.
    - APP_CODE_NUM_LIMIT: Maximum number of AppCodes you can create for an app.
    - REGION_MANAGER_WHITELIST_SERVICES: Whitelist of services that are not verified by the region manager.
    - API_SWAGGER_NUM_LIMIT: Maximum number of Swagger files you can bind to an API group.
    - API_TAG_NUM_LIMIT: Maximum number of tags you can configure for an API.
    - LTS_SWITCH: Whether to enable LTS log reporting.
    - APP_KEY_SECRET_SWITCH: Whether to enable AppKey and AppSecret customization. 1: enable; 2: disable.
    - RESPONSE_NUM_LIMIT: Maximum number of responses you can create for an API group.
    - CONFIG_NUM_LIMIT_PER_APP: Maximum number of configuration items you can set for an app.
    - BACKEND_TOKEN_ALLOW_SWITCH: Whether to allow tenants to transparently transmit tokens to the backend. 1: allow; 2: disallow.
    - APP_TOKEN_SWITCH: Whether to enable AppTokens.
    - API_DESIGNER_SWITCH: Whether to enable the API designer. 1: enable; 2: disable.
    - APP_API_KEY_SWITCH: Whether to enable APP_API_KEY authentication.
    - APP_BASIC_SWITCH: Whether to enable APP_BASIC authentication.
    - APP_JWT_SWITCH: Whether to enable APP_JWT authentication.
    - APP_ROUTE_SWITCH: Whether to enable app routes.
    - PUBLIC_KEY_SWITCH: Whether to enable PUBLIC_KEY backend authentication.
    - APP_SECRET_SWITCH: Whether to enable APP_SECRET authentication.
    - CASCADE_SWITCH: Whether to enable cascaded gateways.
    - IS_INIT_API_PATH_HASH: Whether API path hashing has been performed.
  configs.[N].used
    integer    Used quota of the gateway.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": [
    {
      "config_id": "9",
      "config_name": "API_VERSION_NUM_LIMIT",
      "config_time": "2019-02-12T19:42:19.914989Z",
      "config_value": "10",
      "remark": "xxx",
      "used": 0
    },
    {
      "config_id": "8",
      "config_name": "APIGROUP_DOMAIN_NUM_LIMIT",
      "config_time": "2019-02-12T19:42:19.914989Z",
      "config_value": "5",
      "remark": "xxx",
      "used": 0
    }
  ],
  "size": 2,
  "total": 43
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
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
