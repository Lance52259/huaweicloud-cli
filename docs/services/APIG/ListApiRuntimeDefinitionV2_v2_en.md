# ListApiRuntimeDefinitionV2

This API is used to query the runtime definition of an API in a specified environment. The runtime definition of an API in the RELEASE environment is queried if no environment is specified.

The definition of an API is classified into the following types:
- Temporary definition: definition of an API used after the API was last edited.
- Runtime definition: snapshot of the temporary definition of an API captured when the API is published in an environment.

The runtime definition of an API is accessed when the API is called in an environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/runtime/{{api_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --env_id
    optional    string    query    ID of the environment in which the API is published.
```

## Examples

```bash
hcloud APIG ListApiRuntimeDefinitionV2/v2 --cli-profile=profileName --project_id=value --api_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  auth_opt.app_code_auth_type
    string    Indicates whether AppCode authentication is enabled. This parameter is valid only if auth_type is set to App. The default value is DISABLE.
    - DISABLE: AppCode authentication is disabled.
    - HEADER: AppCode authentication is enabled and the AppCode is located in the header.
  auth_type
    string    API authentication mode. Options:
    - NONE
    - APP
    - IAM
    - AUTHORIZER: custom authentication. When auth_type is set to AUTHORIZER, the authorizer_id field is mandatory.
  authorizer_id
    string    ID of the frontend custom authorizer
  backend_type
    string    Backend type. Options:
    - HTTP: web backend
    - FUNCTION: FunctionGraph backend. When backend_type is set to FUNCTION, the func_info field is mandatory.
    - MOCK: mock backend. When backend_type is set to MOCK, the mock_info field is mandatory.
    - GRPC: gRPC backend.
  body_remark
    string    API request body, which can be an example request body, media type, or parameters. Ensure that the request body does not exceed 20,480 characters.
  content_type
    string    Request content type:
    
    application/json
    application/xml
    multipart/form-data
    text/plain
  cors
    boolean    Indicates whether CORS is supported.
    - TRUE: supported
    - FALSE: not supported
  domain_name
    string    Custom domain name bound to the API.
    
    Currently, this parameter is not supported.
  group_id
    string    ID of the API group to which the API belongs.
  is_send_fg_body_base64
    boolean    Specifies whether to perform Base64 encoding on the body for interaction with FunctionGraph. The body does not need to be encoded using Base64 only when content_type is set to application/json. 
    Application scenario: 
    - Custom authentication
    - Bound circuit breaker plug-in with FunctionGraph backend downgrade policy
    - APIs with FunctionGraph backend
  match_mode
    string    API matching mode:
    - SWA: Prefix match
    - NORMAL: Exact match
    Default value: NORMAL
  name
    string    API name.
    
    
    
    It can contain 3 to 255 characters, starting with a letter or digit. Only letters, digits, and these special characters are allowed: -_./:()
  remark
    string    API description. It cannot exceed 255 characters.
  req_method
    string    API request method. If the request protocol is set to GRPC, the request method is fixed to POST.
  req_protocol
    string    API request protocol:
    - HTTP
    - HTTPS
    - BOTH: Both HTTP and HTTPS are supported.
    - GRPCS
  req_uri
    string    Request address, which can contain request parameters enclosed with braces ({}). For example, /getUserInfo/{userId}. Special characters, such as asterisks (*), slashes (/), percent signs (%), hyphens (-), underscores (_), and periods (.), are allowed. It can contain a maximum of 512 characters and must comply with URI specifications.
    
    > The address must comply with the URI specifications.
  response_id
    string    Group response ID.
  result_failure_sample
    string    Example response for a failed request. Ensure that the response does not exceed 20,480 characters.
     
    
    This is unavailable if the request protocol is set to GRPC.
  result_normal_sample
    string    Example response for a successful request. Ensure that the response does not exceed 20,480 characters.
     
    
    This is unavailable if the request protocol is set to GRPC.
  roma_app_id
    string    Integration application ID.
    
    Currently, this parameter is not supported.
  sampling_param
    string    Sampling parameter. 
    - When sampling by percentage, the value of this parameter is an integer ranging from 0 to 100. The default value is 100, which indicates all requests are sampled. It is recommended that align the value with the backend sampling percentage.
  sampling_strategy
    string    Sampling policy. This parameter is mandatory when tracing is enabled. 
    - RATE: sampling by percentage
  tag
    string    Tag.
    
    This field will be deprecated. You can use the tags field instead.
  tags.[N]
    array<string>    Tag. Use letters, digits, and special characters (-*#%.:_) and start with a letter. By default, 10 tags are supported. To increase the quota, contact technical support to modify the API_TAG_NUM_LIMIT configuration.
  trace_enabled
    boolean    Whether to enable tracing. By default, it is disabled.
  type
    integer    API type.
    - 1: public API
    - 2: private API
  version
    string    API version.
  group_name
    string    Name of the API group to which the API belongs.
  id
    string    API ID.
  publish_id
    string    Publication record ID.
  req_params.[N]
    array<string>    Request parameters.
  run_env_id
    string    ID of the environment in which the API has been published.
  run_env_name
    string    Name of the environment in which the API has been published.
  sl_domain
    string    Subdomain name of the API group.
  sl_domains.[N]
    array<string>    Subdomain names that APIG automatically allocates to the API group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_opt": {
    "app_code_auth_type": "DISABLE"
  },
  "auth_type": "AUTHORIZER",
  "authorizer_id": "8d0443832a194eaa84244e0c1c1912ac",
  "backend_type": "HTTP",
  "cors": false,
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "group_name": "api_group_001",
  "id": "5f918d104dc84480a75166ba99efff21",
  "match_mode": "NORMAL",
  "name": "Api_http",
  "publish_id": "9191cdb430724d4b8586ed7f1b962ca2",
  "remark": "Web backend API",
  "req_method": "GET",
  "req_protocol": "HTTPS",
  "req_uri": "/test/http",
  "result_failure_sample": "Example failure response",
  "result_normal_sample": "Example success response",
  "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "run_env_name": "RELEASE",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "type": 1,
  "version": "V0.0.1"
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
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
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
