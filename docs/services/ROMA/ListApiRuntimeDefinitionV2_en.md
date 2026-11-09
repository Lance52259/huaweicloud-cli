# ListApiRuntimeDefinitionV2

This API is used to query the runtime definition of an API in a specified environment. The runtime definition of an API in the RELEASE environment is queried if no environment is specified.

 The definition of an API is classified into the following types:
 - Temporary definition: definition of an API used after the API was last edited.
 - Runtime definition: snapshot of the temporary definition of an API captured when the API is published in an environment.

 The runtime definition of an API is accessed when the API is called in an environment.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/runtime/{{api_id}}`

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
    required    string    path    Instance ID.
  --env_id
    optional    string    query    ID of the environment in which the API was published.
```

## Examples

```bash
hcloud ROMA ListApiRuntimeDefinitionV2 --cli-profile=profileName --project_id=value --api_id=value --instance_id=value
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
    string    API authentication mode. The site does not support IAM authentication.
     - NONE
     - APP
     - IAM
     - AUTHORIZER
  authorizer_id
    string    ID of the frontend custom authorizer.
  backend_type
    string    Backend type. The site do not support FunctionGraph backend.
     - HTTP: web backend
     - FUNCTION: FunctionGraph backend
     - MOCK: Mock backend
  body_remark
    string    API request body, which can be an example request body, media type, or parameters. Ensure that the response does not exceed 20,480 characters.
  content_type
    string    Request content type:
    
     application/json
     application/xml
     multipart/form-date
     text/plain
  cors
    boolean    Whether CORS is supported.
     - TRUE: supported
     - FALSE: not supported
  domain_name
    string    User-defined domain name bound to the API. If a user-defined domain name is used, the roma_app_id field is mandatory.
  group_id
    string    ID of the API group to which the API belongs.
  match_mode
    string    Route matching mode.
     - SWA: prefix match
     - NORMAL: exact match
     The default value is NORMAL.
  name
    string    API name.
    
     The value can contain 3 to 255 characters, including letters, digits, hyphens (-), underscores (_), periods (.), slashes (/), parentheses, and colons (:). The value must start with a letter or digit.
     > Characters must be encoded using UTF-8 or Unicode.
  remark
    string    Description of the API, which cannot contain < and >.
    
     > Characters must be encoded using UTF-8 or Unicode.
  req_method
    string    API request method.
  req_protocol
    string    API request protocol.
     - HTTP
     - HTTPS
     - BOTH: Both HTTP and HTTPS are supported.
  req_uri
    string    Request address, which can contain request parameters enclosed with brackets ({}). For example, /getUserInfo/{userId}. The request address can contain special characters, such as asterisks (*), percent signs (%), hyphens (-), and underscores (_). It can contain a maximum of 512 characters and must comply with URI specifications.
    
    
     The request address must comply with URI specifications.
  response_id
    string    Group response ID.
    
     This parameter is currently not supported.
  result_failure_sample
    string    Example response for a failed request.
     > Characters must be encoded using UTF-8 or Unicode.
  result_normal_sample
    string    Example response for a successful request.
     > Characters must be encoded using UTF-8 or Unicode.
  roma_app_id
    string    ID of the integration application to which an API belongs.
    
     This parameter is mandatory when the API group is a global group or when an API is bound to a user-defined domain name.
  tag
    string    Tag.
    
     This field will be deprecated. You can use the tags field instead.
  tags.[N]
    array<string>    Tags.
    
     The value can contain letters, digits, and special characters (-*#%.:_) and must start with a letter. You can enter multiple tags and separate them with commas (,).
    
     By default, 10 tags are supported. To increase the quota, contact technical support to modify the API_TAG_NUM_LIMIT configuration.
  type
    integer    API type. This parameter is not used currently.
     - 1: public
     - 2: private
  version
    string    API version.
  group_name
    string    API group name.
  id
    string    API ID.
  publish_id
    string    Publication record ID.
  req_params.[N]
    array<string>    Request parameter list.
  run_env_id
    string    ID of the environment in which the API has been published.
  run_env_name
    string    Name of the environment in which the API has been published.
  sl_domain
    string    Subdomain name of the API group.
  sl_domains.[N]
    array<string>    List of subdomain names that ROMA Connect automatically allocates to the API group.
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
  "remark": "Web backend Api",
  "req_method": "GET",
  "req_protocol": "HTTPS",
  "req_uri": "/test/http",
  "result_failure_sample": "Failure response example",
  "result_normal_sample": "Normal response example",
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
