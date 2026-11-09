# ListApiVersionDetailV2

This API is used to query the details of a specified API version.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/versions/{{version_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --version_id
    required    string    path    API version number.
```

## Examples

```bash
hcloud ROMA ListApiVersionDetailV2 --cli-profile=profileName --project_id=value --instance_id=value --version_id=value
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
  api_group_info.id
    string    No.
  api_group_info.name
    string    API group name.
  api_group_info.on_sell_status
    integer    Indicates whether the API group has been listed on the marketplace. The value can be:
     - 1: published
     - 2: not published
     - 3: being reviewed
    
     ROMAConnect is not connected to the marketplace. The default value 2 is returned.
  api_group_info.register_time
    string    Creation time.
  api_group_info.sl_domain
    string    Subdomain name that the system automatically allocates to the API group.
  api_group_info.status
    integer    Status.
     - 1: Valid
  api_group_info.update_time
    string    Last modification time.
  api_group_info.url_domains.[N].cname_status
    integer    CNAME resolution status of the domain name.
     - 1: not resolved
     - 2: resolving
     - 3: resolved
     - 4: resolving failed
  api_group_info.url_domains.[N].domain
    string    Domain name.
  api_group_info.url_domains.[N].id
    string    Domain ID.
  api_group_info.url_domains.[N].min_ssl_version
    string    Minimum SSL version. TLS 1.1 and TLS 1.2 are supported.
  api_group_info.url_domains.[N].ssl_id
    string    SSL certificate ID.
  api_group_info.url_domains.[N].ssl_name
    string    SSL certificate name.
  arrange_necessary
    integer    Indicates whether orchestration is required.
  backend_api.authorizer_id
    string    Backend custom authorizer ID.
  backend_api.enable_client_ssl
    boolean    Whether to enable two-way authentication.
  backend_api.remark
    string    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  backend_api.req_method
    string    Request method.
  backend_api.req_protocol
    string    Request protocol.
  backend_api.req_uri
    string    Request URI. The value can contain request parameters identified by braces ({}), for example, /getUserInfo/{userId}. Special characters such as * % - _ . are supported. The total length cannot exceed 512 characters and must meet the URI specifications.
    
    
     Environment variables are supported. If environment variables are used, each variable name is a string of 3 to 32 characters. The string consists of letters, digits, hyphens (-), and underscores (_) and must start with an English letter.
    
     The value must comply with the URI specifications.
  backend_api.retry_count
    string    Number of retry times for the ROMA Connect APIC to request the backend service. The default value is -1. The value ranges from -1 to 10.
  backend_api.timeout
    integer    Timeout interval allowed for ROMA Connect APIC to request the backend service.
    
     The unit is millisecond. The default value will be used if the specified value is outside the allowable range.
  backend_api.url_domain
    string    Address of the backend service.
    
     The value consists of the host (IP address or domain name) and port number. The total length cannot exceed 255 characters. The format is Host name:Port number (for example, apig.example.com:7443). If the port number is not specified, the default HTTPS port number is 443, and the default HTTP port number is 80.
    
    
     Environment variables are supported. If environment variables are used, each variable name is a string of 3 to 32 characters. The string consists of letters, digits, underscores (_), and hyphens (-), and must start with an English letter.
  backend_api.version
    string    Web backend version, which can contain a maximum of 16 characters.
  backend_api.id
    string    ID.
  backend_api.register_time
    string    Registration time.
  backend_api.status
    integer    Backend status.
     - 1: valid
  backend_api.update_time
    string    Update time.
  backend_api.vpc_channel_info.cascade_flag
    boolean    Indicates whether to use the cascading mode.
    
     This parameter is currently not supported.
  backend_api.vpc_channel_info.ecs_id
    string    Cloud server ID.
  backend_api.vpc_channel_info.ecs_name
    string    Cloud server name.
  backend_api.vpc_channel_info.vpc_channel_id
    string    VPC channel ID.
  backend_api.vpc_channel_info.vpc_channel_port
    string    VPC channel port.
  backend_api.vpc_channel_info.vpc_channel_proxy_host
    string    Proxy host.
  backend_api.vpc_channel_status
    integer    Indicates whether to use a VPC channel.
     - 1: A VPC channel is used.
     - 2: No VPC channel is used.
  group_name
    string    API group name.
  group_version
    string    Version of the API group to which the API belongs.
  id
    string    API ID.
  ld_api_id
    string    ID of the custom backend API when the API backend is a custom backend.
  publish_id
    string    Publication record ID.
    
     You can separate multiple publication records with vertical bars (|).
  publish_time
    string    Publish time.
    
     If multiple records exist at the publish time, separate them with vertical bars (|).
  register_time
    string    Time when the API was registered.
  roma_app_name
    string    Name of the integration application to which the API belongs.
  run_env_id
    string    ID of the environment in which the API was published.
  run_env_name
    string    Name of the environment in which the API was published
  status
    integer    API status.
     - 1: valid
  update_time
    string    Time when the API was last modified.
  backend_params.[N]
    array<string>    Backend parameters
  func_info.authorizer_id
    string    Backend custom authorizer ID.
  func_info.function_urn
    string    Function URN.
  func_info.invocation_type
    string    Invocation mode.
     - async: asynchronous
     - sync: synchronous
  func_info.remark
    string    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  func_info.timeout
    integer    Timeout interval allowed for ROMA Connect APIC to request the backend service.
    
     The unit is millisecond. The default value will be used if the specified value is outside the allowable range.
  func_info.version
    string    Version.
  func_info.id
    string    ID.
  func_info.register_time
    string    Registration time.
  func_info.status
    integer    Backend status.
     - 1: valid
  func_info.update_time
    string    Update time.
  mock_info.authorizer_id
    string    Backend custom authorizer ID.
  mock_info.header.[N].key
    string    Customized response header key of the mock backend.
  mock_info.header.[N].remark
    string    Customized response header remark of the mock backend.
  mock_info.header.[N].value
    string    Customized response header value of the mock backend.
  mock_info.remark
    string    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  mock_info.result_content
    string    Response.
  mock_info.status_code
    integer    Customized status code of the mock backend:
     "200": "OK",
     "201": "Created",
     "202": "Accepted",
     "203": "NonAuthoritativeInformation",
     "204": "NoContent",
     "205": "ResetContent",
     "206": "PartialContent",
     "300": "MultipleChoices",
     "301": "MovedPermanently",
     "302": "Found",
     "303": "SeeOther",
     "304": "NotModified",
     "305": "UseProxy",
     "306": "Unused",
     "307": "TemporaryRedirect",
     "400": "BadRequest",
     "401": "Unauthorized",
     "402": "PaymentRequired",
     "403": "Forbidden",
     "404": "NotFound",
     "405": "MethodNotAllowed",
     "406": "NotAcceptable",
     "407": "ProxyAuthenticationRequired",
     "408": "RequestTimeout",
     "409": "Conflict",
     "410": "Gone",
     "411": "LengthRequired",
     "412": "PreconditionFailed",
     "413": "RequestEntityTooLarge",
     "414": "RequestURITooLong",
     "415": "UnsupportedMediaType",
     "416": "RequestedRangeNotSatisfiable",
     "417": "ExpectationFailed",
     "450": "ParameterRequried",
     "451": "MethodConnectException",
     "500": "InternalServerError",
     "501": "NotImplemented",
     "502": "BadGateway",
     "503": "ServiceUnavailable",
     "504": "GatewayTimeout",
     "505": "HTTPVersionNotSupported",
  mock_info.version
    string    Version. Ensure that the version does not exceed 64 characters.
  mock_info.id
    string    ID.
  mock_info.register_time
    string    Registration time.
  mock_info.status
    integer    Backend status.
     - 1: valid
  mock_info.update_time
    string    Update time.
  policy_functions.[N]
    array<string>    FunctionGraph policy backends. Not supported currently.
  policy_mocks.[N]
    array<string>    Mock policy backends
  req_params.[N]
    array<string>    Request parameters.
  backend_api.authorizer_id
    string    Backend custom authorizer ID.
  backend_api.enable_client_ssl
    boolean    Whether to enable two-way authentication.
  backend_api.remark
    string    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  backend_api.req_method
    string    Request method.
  backend_api.req_protocol
    string    Request protocol.
  backend_api.req_uri
    string    Request URI. The value can contain request parameters identified by braces ({}), for example, /getUserInfo/{userId}. Special characters such as * % - _ . are supported. The total length cannot exceed 512 characters and must meet the URI specifications.
    
    
     Environment variables are supported. If environment variables are used, each variable name is a string of 3 to 32 characters. The string consists of letters, digits, hyphens (-), and underscores (_) and must start with an English letter.
    
     The value must comply with the URI specifications.
  backend_api.retry_count
    string    Number of retry times for the ROMA Connect APIC to request the backend service. The default value is -1. The value ranges from -1 to 10.
  backend_api.timeout
    integer    Timeout interval allowed for ROMA Connect APIC to request the backend service.
    
     The unit is millisecond. The default value will be used if the specified value is outside the allowable range.
  backend_api.url_domain
    string    Address of the backend service.
    
     The value consists of the host (IP address or domain name) and port number. The total length cannot exceed 255 characters. The format is Host name:Port number (for example, apig.example.com:7443). If the port number is not specified, the default HTTPS port number is 443, and the default HTTP port number is 80.
    
    
     Environment variables are supported. If environment variables are used, each variable name is a string of 3 to 32 characters. The string consists of letters, digits, underscores (_), and hyphens (-), and must start with an English letter.
  backend_api.version
    string    Web backend version, which can contain a maximum of 16 characters.
  backend_api.id
    string    ID.
  backend_api.register_time
    string    Registration time.
  backend_api.status
    integer    Backend status.
     - 1: valid
  backend_api.update_time
    string    Update time.
  backend_api.vpc_channel_info.cascade_flag
    boolean    Indicates whether to use the cascading mode.
    
     This parameter is currently not supported.
  backend_api.vpc_channel_info.ecs_id
    string    Cloud server ID.
  backend_api.vpc_channel_info.ecs_name
    string    Cloud server name.
  backend_api.vpc_channel_info.vpc_channel_id
    string    VPC channel ID.
  backend_api.vpc_channel_info.vpc_channel_port
    string    VPC channel port.
  backend_api.vpc_channel_info.vpc_channel_proxy_host
    string    Proxy host.
  backend_api.vpc_channel_status
    integer    Indicates whether to use a VPC channel.
     - 1: A VPC channel is used.
     - 2: No VPC channel is used.
  policy_https.[N]
    array<string>    Web policy backends
  publish_time
    string    Time when the API version is published.
  sl_domain
    string    Subdomain name that ROMA Connect automatically allocates to the API group.
  sl_domains.[N]
    array<string>    List of subdomain names that ROMA Connect automatically allocates to the API group.
  version_id
    string    API version ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "arrange_necessary": 2,
  "auth_opt": [
    {
      "app_code_auth_type": "DISABLE"
    }
  ],
  "auth_type": "AUTHORIZER",
  "authorizer_id": "8d0443832a194eaa84244e0c1c1912ac",
  "backend_api": {
    "id": "1ce8fda3586d4371bd83c955df37e102",
    "register_time": "2020-07-31T12:42:51Z",
    "req_method": "GET",
    "req_protocol": "HTTPS",
    "req_uri": "/test/benchmark",
    "status": 1,
    "timeout": 5000,
    "update_time": "2020-08-02T16:32:47.077029Z",
    "url_domain": "56a7d7358e1b42459c9d730d65b14e59",
    "vpc_channel_info": {
      "cascade_flag": false,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "vpc_channel_port": 0,
      "vpc_channel_proxy_host": "www.example.com"
    },
    "vpc_channel_status": 1
  },
  "backend_params": [
    {
      "id": "8cb2eba19e7a4423a4e835647a8b8d76",
      "location": "HEADER",
      "name": "X-CONSTANT-HEADER",
      "origin": "CONSTANT",
      "remark": "constant_demo",
      "value": "demo"
    },
    {
      "id": "216ddda836e74d528f364ff589d9dd21",
      "location": "HEADER",
      "name": "app-id",
      "origin": "SYSTEM",
      "remark": "Application ID of the invoker.",
      "value": "$context.appId"
    }
  ],
  "backend_type": "HTTP",
  "cors": false,
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "group_name": "api_group_001",
  "id": "5f918d104dc84480a75166ba99efff21",
  "match_mode": "NORMAL",
  "name": "Api_http",
  "publish_time": "2020-08-03T01:36:00Z",
  "register_time": "2020-07-31T12:42:51Z",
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
  "status": 1,
  "type": 1,
  "update_time": "2020-08-02T16:32:47.046289Z",
  "version": "V0.0.1",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
  "error_code": "APIG.3022",
  "error_msg": "The API version does not exist,id:ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
