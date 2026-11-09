# ListApiVersionDetailV2

This API is used to query the details of a specified API version.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/versions/{{version_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --version_id
    required    string    path    API version.
```

## Examples

```bash
hcloud APIG ListApiVersionDetailV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --version_id=value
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
  api_group_info.id
    string    ID.
  api_group_info.name
    string    API group name.
  api_group_info.on_sell_status
    integer    Indicates whether the API group has been listed on KooGallery.
    - 1: listed
    - 2: not listed
    - 3: under review
    
    [Not supported currently.](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
  api_group_info.register_time
    string    Creation time.
  api_group_info.sl_domain
    string    Subdomain name that APIG automatically allocates to the API group.
  api_group_info.sl_domain_access_enabled
    boolean    Whether the debugging domain name is accessible. Options: true and false.
  api_group_info.status
    integer    Status.
      - 1: valid
  api_group_info.update_time
    string    Last modification time.
  api_group_info.url_domains.[N].cname_status
    integer    CNAME resolution status of the domain name.
    - 1: not resolved
    - 2: resolving
    - 3: resolved
    - 4: resolution failed
  api_group_info.url_domains.[N].domain
    string    Domain name.
  api_group_info.url_domains.[N].id
    string    Domain ID.
  api_group_info.url_domains.[N].ingress_http_port
    integer    Inbound HTTP port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 80. Other valid ports must be included in the HTTP inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 80 is used. If this parameter is set, https_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  api_group_info.url_domains.[N].ingress_https_port
    integer    Inbound HTTPS port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 443. Other valid ports must be included in the HTTPS inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 443 is used. If this parameter is set, http_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  api_group_info.url_domains.[N].is_has_trusted_root_ca
    boolean    Whether a trusted root certificate (CA) exists. This parameter is true only when all certificates bound to the domain name have a trusted root CA.
  api_group_info.url_domains.[N].min_ssl_version
    string    Minimum SSL version. TLS 1.1 and TLS 1.2 are supported.
  api_group_info.url_domains.[N].ssl_id
    string    SSL certificate ID. This field displays the corresponding RSA certificate ID when the bound certificate is of RSA type.
  api_group_info.url_domains.[N].ssl_infos.[N].algorithm_type
    string    Certificate algorithm type:
    - RSA
    - ECC
    - SM2
  api_group_info.url_domains.[N].ssl_infos.[N].is_has_trusted_root_ca
    boolean    Whether a trusted root certificate (CA) exists. The value is true if trusted_root_ca exists in the bound certificate.
  api_group_info.url_domains.[N].ssl_infos.[N].ssl_id
    string    SSL certificate ID.
  api_group_info.url_domains.[N].ssl_infos.[N].ssl_name
    string    SSL certificate name.
  api_group_info.url_domains.[N].ssl_infos.[N].type
    integer    Certificate scope:
    - 1: current gateway
    - 2: global
  api_group_info.url_domains.[N].ssl_name
    string    SSL certificate name. This field displays the corresponding RSA certificate name when the bound certificate is of RSA type.
  api_group_info.url_domains.[N].verified_client_certificate_enabled
    boolean    Whether to enable client certificate verification. This parameter is available only when a certificate is bound. It is enabled by default if trusted_root_ca exists, and disabled if trusted_root_ca does not exist.
  arrange_necessary
    integer    Indicates whether to enable orchestration.
  backend_api.authorizer_id
    string    Backend custom authorizer ID.
  backend_api.enable_client_ssl
    boolean    Indicates whether to enable two-way authentication.
  backend_api.enable_sm_channel
    boolean    Indicates whether to enable SM cryptographic algorithms.
    
    This feature is only available if the gateway supports the SM cryptographic algorithms.
  backend_api.member_group_url_infos.[N].member_group_id
    string    ID of the backend server group.
  backend_api.member_group_url_infos.[N].req_method
    string    Request method.
  backend_api.member_group_url_infos.[N].req_protocol
    string    Request protocol.
  backend_api.member_group_url_infos.[N].req_uri
    string    Request address. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    > The address must comply with the URI specifications.
  backend_api.remark
    string    Description. It cannot exceed 255 characters.
  backend_api.req_method
    string    Request method. This is fixed to POST for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  backend_api.req_protocol
    string    Request protocol. You can select GRPC or GRPCS for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  backend_api.req_uri
    string    Request address. If vpc_channel_status is set to 1 or 2, this parameter is mandatory. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
    > The address must comply with the URI specifications.
    
    For the GRPC backend, the request address is fixed to /.
  backend_api.retry_count
    string    Number of retry attempts to request the backend service. The default value is –1. The value ranges from –1 to 10.
    
    –1 indicates that idempotent APIs will retry once and non-idempotent APIs will not retry. POST and PATCH are non-idempotent. GET, HEAD, PUT, OPTIONS, and DELETE are idempotent.
  backend_api.timeout
    integer    Timeout allowed for APIG to request the backend service. You can set the maximum timeout using the backend_timeout configuration item. The maximum value is 600,000.
    
    Unit: ms.
  backend_api.url_domain
    string    Address of the backend service. This parameter is required when no VPC channel is used.
    
    
    It consists of a domain name or IP address and a port number. Maximum length: 255 characters. It must be in the format "Host name:Port number", for example, apig.example.com:7443. If the port number is not specified, the default HTTPS port 443 or the default HTTP port 80 is used.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  backend_api.version
    string    Web backend version, which can contain a maximum of 16 characters.
  backend_api.id
    string    ID.
  backend_api.register_time
    string    Registration time.
  backend_api.status
    integer    Backend service status.
      - 1: valid
  backend_api.update_time
    string    Update time.
  backend_api.vpc_channel_info.cascade_flag
    boolean    Indicates whether to use the cascading mode.
    
    Currently, this parameter is not supported.
  backend_api.vpc_channel_info.ecs_id
    string    Cloud server ID.
  backend_api.vpc_channel_info.ecs_name
    string    Cloud server name.
  backend_api.vpc_channel_info.vpc_channel_id
    string    VPC channel ID.
  backend_api.vpc_channel_info.vpc_channel_port
    integer    VPC channel port.
  backend_api.vpc_channel_info.vpc_channel_proxy_host
    string    Proxy host.
  backend_api.vpc_channel_status
    integer    Indicates whether to use a VPC channel.
    - 1: A VPC channel is used.
    - 2: No VPC channel is used.
  group_name
    string    Name of the API group to which the API belongs.
  group_version
    string    Version of the API group to which the API belongs.
    
    The default value is V1. Other versions are not supported.
  id
    string    API ID.
  ld_api_id
    string    ID of the corresponding custom backend API.
    
    Currently, this parameter is not supported.
  publish_id
    string    Publication record ID.
    
    Separate multiple publication record IDs with vertical bars (|).
  publish_time
    string    Publication time.
    
    Separate the time of multiple publication records with vertical bars (|).
  register_time
    string    Time when the API is registered.
  roma_app_name
    string    Name of the integration application to which the API belongs.
    
    Currently, this parameter is not supported.
  run_env_id
    string    ID of the environment in which the API has been published.
    
    Separate multiple environment IDs with vertical bars (|).
  run_env_name
    string    Name of the environment in which the API has been published.
    
    Separate multiple environment names with vertical bars (|).
  status
    integer    App status.
      - 1: valid
  update_time
    string    Time when the API was last modified.
  backend_params.[N]
    array<string>    Backend parameters.
  func_info.alias_urn
    string    Function alias URN.
     
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  func_info.authorizer_id
    string    Backend custom authorizer ID.
  func_info.function_urn
    string    Function URN.
  func_info.invocation_type
    string    Invocation mode.
    - async: asynchronous
    - sync: synchronous
  func_info.network_type
    string    Function network architecture.
    - V1: non-VPC
    - V2: VPC
  func_info.remark
    string    Description. It cannot exceed 255 characters.
  func_info.req_protocol
    string    Backend request protocol of a function. The value can be HTTPS (default) or GRPCS (available when the frontend request protocol is GRPCS).
  func_info.timeout
    integer    Timeout allowed for APIG to request the backend service. If the function network architecture is set to V1, the maximum timeout is 60,000. If the network architecture is set to V2, the maximum timeout is 600,000 and can be modified by using the gateway parameter backend_timeout.
    
    
    
    Unit: ms.
  func_info.version
    string    Function version.
     
    If both a function alias URN and version are passed, only the alias URN will be used.
  func_info.id
    string    ID.
  func_info.register_time
    string    Registration time.
  func_info.status
    integer    Backend service status.
      - 1: valid
  func_info.update_time
    string    Update time.
  mock_info.authorizer_id
    string    Backend custom authorizer ID.
  mock_info.remark
    string    Description. It cannot exceed 255 characters.
  mock_info.result_content
    string    Response.
  mock_info.version
    string    Function version. It cannot exceed 64 characters.
  mock_info.id
    string    ID.
  mock_info.register_time
    string    Registration time.
  mock_info.status
    integer    Backend service status.
      - 1: valid
  mock_info.update_time
    string    Update time.
  policy_functions.[N]
    array<string>    FunctionGraph backend policies.
  policy_mocks.[N]
    array<string>    Mock backend policies.
  req_params.[N]
    array<string>    Request parameters.
  backend_api.authorizer_id
    string    Backend custom authorizer ID.
  backend_api.enable_client_ssl
    boolean    Indicates whether to enable two-way authentication.
  backend_api.enable_sm_channel
    boolean    Indicates whether to enable SM cryptographic algorithms.
    
    This feature is only available if the gateway supports the SM cryptographic algorithms.
  backend_api.member_group_url_infos.[N].member_group_id
    string    ID of the backend server group.
  backend_api.member_group_url_infos.[N].req_method
    string    Request method.
  backend_api.member_group_url_infos.[N].req_protocol
    string    Request protocol.
  backend_api.member_group_url_infos.[N].req_uri
    string    Request address. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    > The address must comply with the URI specifications.
  backend_api.remark
    string    Description. It cannot exceed 255 characters.
  backend_api.req_method
    string    Request method. This is fixed to POST for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  backend_api.req_protocol
    string    Request protocol. You can select GRPC or GRPCS for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  backend_api.req_uri
    string    Request address. If vpc_channel_status is set to 1 or 2, this parameter is mandatory. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
    > The address must comply with the URI specifications.
    
    For the GRPC backend, the request address is fixed to /.
  backend_api.retry_count
    string    Number of retry attempts to request the backend service. The default value is –1. The value ranges from –1 to 10.
    
    –1 indicates that idempotent APIs will retry once and non-idempotent APIs will not retry. POST and PATCH are non-idempotent. GET, HEAD, PUT, OPTIONS, and DELETE are idempotent.
  backend_api.timeout
    integer    Timeout allowed for APIG to request the backend service. You can set the maximum timeout using the backend_timeout configuration item. The maximum value is 600,000.
    
    Unit: ms.
  backend_api.url_domain
    string    Address of the backend service. This parameter is required when no VPC channel is used.
    
    
    It consists of a domain name or IP address and a port number. Maximum length: 255 characters. It must be in the format "Host name:Port number", for example, apig.example.com:7443. If the port number is not specified, the default HTTPS port 443 or the default HTTP port 80 is used.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  backend_api.version
    string    Web backend version, which can contain a maximum of 16 characters.
  backend_api.id
    string    ID.
  backend_api.register_time
    string    Registration time.
  backend_api.status
    integer    Backend service status.
      - 1: valid
  backend_api.update_time
    string    Update time.
  backend_api.vpc_channel_info.cascade_flag
    boolean    Indicates whether to use the cascading mode.
    
    Currently, this parameter is not supported.
  backend_api.vpc_channel_info.ecs_id
    string    Cloud server ID.
  backend_api.vpc_channel_info.ecs_name
    string    Cloud server name.
  backend_api.vpc_channel_info.vpc_channel_id
    string    VPC channel ID.
  backend_api.vpc_channel_info.vpc_channel_port
    integer    VPC channel port.
  backend_api.vpc_channel_info.vpc_channel_proxy_host
    string    Proxy host.
  backend_api.vpc_channel_status
    integer    Indicates whether to use a VPC channel.
    - 1: A VPC channel is used.
    - 2: No VPC channel is used.
  policy_https.[N]
    array<string>    Web backend policies.
  publish_time
    string    Time when the API version is published.
  sl_domain
    string    Subdomain name that API Gateway automatically allocates to the API group.
  sl_domains.[N]
    array<string>    Subdomain names that APIG automatically allocates to the API group.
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
    "retry_count": "-1",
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
      "remark": "App ID of the API caller",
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
  "remark": "Web backend API",
  "req_method": "GET",
  "req_protocol": "HTTPS",
  "req_uri": "/test/http",
  "result_failure_sample": "Example failure response",
  "result_normal_sample": "Example success response",
  "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "run_env_name": "RELEASE",
  "sampling_param": "10",
  "sampling_strategy": "RATE",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "trace_enabled": true,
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
