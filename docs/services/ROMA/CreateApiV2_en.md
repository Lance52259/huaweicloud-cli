# CreateApiV2

This API is used to create an API. API is an interface that encapsulates a set of service capabilities.

The definition of an API defines how the API is called by users and how ROMA Connect accesses the actual backend service requested by users. APIC supports three backend types: HTTP/HTTPS web, FunctionGraph and Mock.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --auth_type
    required    string    body    API authentication mode. The site does not support IAM authentication.
     - NONE
     - APP
     - IAM
     - AUTHORIZER
  --backend_type
    required    string    body    Backend type. The site do not support FunctionGraph backend.
     - HTTP: web backend
     - FUNCTION: FunctionGraph backend
     - MOCK: Mock backend
  --group_id
    required    string    body    ID of the API group to which the API belongs.
  --name
    required    string    body    API name.
    
     The value can contain 3 to 255 characters, including letters, digits, hyphens (-), underscores (_), periods (.), slashes (/), parentheses, and colons (:). The value must start with a letter or digit.
     > Characters must be encoded using UTF-8 or Unicode.
  --req_method
    required    string    body    API request method.
  --req_protocol
    required    string    body    API request protocol.
     - HTTP
     - HTTPS
     - BOTH: Both HTTP and HTTPS are supported.
  --req_uri
    required    string    body    Request address, which can contain request parameters enclosed with brackets ({}). For example, /getUserInfo/{userId}. The request address can contain special characters, such as asterisks (*), percent signs (%), hyphens (-), and underscores (_). It can contain a maximum of 512 characters and must comply with URI specifications.
    
    
     The request address must comply with URI specifications.
  --type
    required    integer    body    API type. This parameter is not used currently.
     - 1: public
     - 2: private
  --auth_opt.app_code_auth_type
    optional    string    body    Indicates whether AppCode authentication is enabled. This parameter is valid only if auth_type is set to App. The default value is DISABLE.
     - DISABLE: AppCode authentication is disabled.
     - HEADER: AppCode authentication is enabled and the AppCode is located in the header.
  --authorizer_id
    optional    string    body    ID of the frontend custom authorizer.
  --backend_api.authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --backend_api.enable_client_ssl
    optional    boolean    body    Whether to enable two-way authentication.
  --backend_api.remark
    optional    string    body    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  --backend_api.req_method
    optional    string    body    Request method.
  --backend_api.req_protocol
    optional    string    body    Request protocol.
  --backend_api.req_uri
    optional    string    body    Request URI. The value can contain request parameters identified by braces ({}), for example, /getUserInfo/{userId}. Special characters such as * % - _ . are supported. The total length cannot exceed 512 characters and must meet the URI specifications.
    
    
     Environment variables are supported. If environment variables are used, each variable name is a string of 3 to 32 characters. The string consists of letters, digits, hyphens (-), and underscores (_) and must start with an English letter.
    
     The value must comply with the URI specifications.
  --backend_api.retry_count
    optional    string    body    Number of retry times for the ROMA Connect APIC to request the backend service. The default value is -1. The value ranges from -1 to 10.
  --backend_api.timeout
    optional    integer    body    Timeout interval allowed for ROMA Connect APIC to request the backend service.
    
     The unit is millisecond. The default value will be used if the specified value is outside the allowable range.
  --backend_api.url_domain
    optional    string    body    Address of the backend service.
    
     The value consists of the host (IP address or domain name) and port number. The total length cannot exceed 255 characters. The format is Host name:Port number (for example, apig.example.com:7443). If the port number is not specified, the default HTTPS port number is 443, and the default HTTP port number is 80.
    
    
     Environment variables are supported. If environment variables are used, each variable name is a string of 3 to 32 characters. The string consists of letters, digits, underscores (_), and hyphens (-), and must start with an English letter.
  --backend_api.version
    optional    string    body    Web backend version, which can contain a maximum of 16 characters.
  --backend_api.vpc_channel_info.cascade_flag
    optional    boolean    body    Indicates whether to use the cascading mode.
    
     This parameter is currently not supported.
  --backend_api.vpc_channel_info.ecs_id
    optional    string    body    Cloud server ID.
  --backend_api.vpc_channel_info.ecs_name
    optional    string    body    Cloud server name.
  --backend_api.vpc_channel_info.vpc_channel_id
    optional    string    body    VPC channel ID.
  --backend_api.vpc_channel_info.vpc_channel_port
    optional    string    body    VPC channel port.
  --backend_api.vpc_channel_info.vpc_channel_proxy_host
    optional    string    body    Proxy host.
  --backend_api.vpc_channel_status
    optional    integer    body    Indicates whether to use a VPC channel.
     - 1: A VPC channel is used.
     - 2: No VPC channel is used.
  --backend_params.[N].location
    optional    string    body    Parameter location. The value can be PATH, QUERY, or HEADER.
  --backend_params.[N].name
    optional    string    body    Parameter name,
     which must start with a letter and can only contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --backend_params.[N].origin
    optional    string    body    Parameter type. The value can be REQUEST, CONSTANT, and SYSTEM.
  --backend_params.[N].remark
    optional    string    body    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  --backend_params.[N].value
    optional    string    body    Parameter value, which can contain a maximum of 255 characters.
     If the origin type is REQUEST, the value of this field is the parameter name in req_params.
    
     If the origin type is CONSTANT, the value of this field is the actual value of the parameter.
    
     If the origin type is SYSTEM, the value of this parameter is the name of a system parameter. The system parameters are classified into gateway built-in parameters, frontend authentication parameters, and backend authentication parameters. When the frontend authentication mode of the API is customized, you can set frontend authentication parameters. When backend authentication is enabled for the API, you can set backend authentication parameters.
    
     The gateway parameters include:
     - $context.sourceIp: source address of the API caller
     - $context.stage: deployment environment of API calling
     - $context.apiName Name of the API
     - $context.apiId: API ID
     - $context.appName Name of the app object of the API caller
     - $context.appId: ID of the app object of the API caller
     - $context.requestId: ID of the trace generated during API calling
     - $context.serverAddr: gateway server address
     - $context.serverName: gateway server name
     - $context.handleTime: API calling processing time
     - $context.providerAppId: application object ID of the API owner, which is not supported currently
    
     Value of a frontend authentication parameter: The prefix is $context.authorizer.frontend.. If you want to return aaa after the customized authentication verification, set this parameter to $context.authorizer.frontend.aaa.
     Value of a backend authentication parameter: The prefix is $context.authorizer.backend.. If you want to return the parameter aaa after the customized authentication verification, set this parameter to $context.authorizer.backend.aaa.
  --body_remark
    optional    string    body    API request body, which can be an example request body, media type, or parameters. Ensure that the response does not exceed 20,480 characters.
  --content_type
    optional    string    body    Request content type:
    
     application/json
     application/xml
     multipart/form-date
     text/plain
  --cors
    optional    boolean    body    Whether CORS is supported.
     - TRUE: supported
     - FALSE: not supported
  --domain_name
    optional    string    body    User-defined domain name bound to the API. If a user-defined domain name is used, the roma_app_id field is mandatory.
  --func_info.authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --func_info.function_urn
    optional    string    body    Function URN.
  --func_info.invocation_type
    optional    string    body    Invocation mode.
     - async: asynchronous
     - sync: synchronous
  --func_info.remark
    optional    string    body    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  --func_info.timeout
    optional    integer    body    Timeout interval allowed for ROMA Connect APIC to request the backend service.
    
     The unit is millisecond. The default value will be used if the specified value is outside the allowable range.
  --func_info.version
    optional    string    body    Version.
  --match_mode
    optional    string    body    Route matching mode.
     - SWA: prefix match
     - NORMAL: exact match
     The default value is NORMAL.
  --mock_info.authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --mock_info.header.[N].key
    optional    string    body    Customized response header key of the mock backend.
  --mock_info.header.[N].remark
    optional    string    body    Customized response header remark of the mock backend.
  --mock_info.header.[N].value
    optional    string    body    Customized response header value of the mock backend.
  --mock_info.remark
    optional    string    body    Description.
     > Characters must be encoded using UTF-8 or Unicode.
  --mock_info.result_content
    optional    string    body    Response.
  --mock_info.status_code
    optional    integer    body    Customized status code of the mock backend:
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
  --mock_info.version
    optional    string    body    Version. Ensure that the version does not exceed 64 characters.
  --policy_functions.[N]
    optional    array<string>    body    FunctionGraph policy backends. Not supported currently.
  --policy_https.[N]
    optional    array<string>    body    Web policy backends
  --policy_mocks.[N]
    optional    array<string>    body    Mock policy backends
  --remark
    optional    string    body    Description of the API, which cannot contain < and >.
    
     > Characters must be encoded using UTF-8 or Unicode.
  --req_params.[N].default_value
    optional    string    body    Default value.
  --req_params.[N].enumerations
    optional    string    body    Enumerated value.
  --req_params.[N].json_schema
    optional    string    body    JSON validation rule.
    
     This parameter is currently not supported.
  --req_params.[N].location
    optional    string    body    Parameter location.
  --req_params.[N].max_num
    optional    integer    body    Maximum value.
    
     This parameter is valid when type is set to NUMBER.
  --req_params.[N].max_size
    optional    integer    body    Maximum length.
    
     This parameter is valid when type is set to STRING.
  --req_params.[N].min_num
    optional    integer    body    Minimum value.
    
     This parameter is valid when type is set to NUMBER.
  --req_params.[N].min_size
    optional    integer    body    Minimum length.
    
     This parameter is valid when type is set to STRING.
  --req_params.[N].name
    optional    string    body    Parameter name.
     The value can contain letters, digits, hyphens (-), underscores (_), and periods (.) and must start with a letter.
  --req_params.[N].pass_through
    optional    integer    body    Indicates whether to transparently transmit the parameter.
     1: The parameter is transparently transmitted.
     2: The parameter is not transparently transmitted.
  --req_params.[N].regular
    optional    string    body    Regular expression validation rule.
    
     This parameter is currently not supported.
  --req_params.[N].remark
    optional    string    body    Description.
     > Characters must be in UTF-8 or Unicode format.
  --req_params.[N].required
    optional    integer    body    Indicates whether the parameter is mandatory.
     1: The parameter is mandatory.
     2: The parameter is optional.
    
     The value of this parameter is 1 if Location is set to PATH, and 2 if Location is set to another value.
  --req_params.[N].sample_value
    optional    string    body    Example value.
  --req_params.[N].type
    optional    string    body    Parameter type.
  --req_params.[N].valid_enable
    optional    integer    body    Indicates whether validity check is enabled.
     - 1: enabled
     - 2: disabled
  --response_id
    optional    string    body    Group response ID.
    
     This parameter is currently not supported.
  --result_failure_sample
    optional    string    body    Example response for a failed request.
     > Characters must be encoded using UTF-8 or Unicode.
  --result_normal_sample
    optional    string    body    Example response for a successful request.
     > Characters must be encoded using UTF-8 or Unicode.
  --roma_app_id
    optional    string    body    ID of the integration application to which an API belongs.
    
     This parameter is mandatory when the API group is a global group or when an API is bound to a user-defined domain name.
  --tag
    optional    string    body    Tag.
    
     This field will be deprecated. You can use the tags field instead.
  --tags.[N]
    optional    array<string>    body    Tags.
    
     The value can contain letters, digits, and special characters (-*#%.:_) and must start with a letter. You can enter multiple tags and separate them with commas (,).
    
     By default, 10 tags are supported. To increase the quota, contact technical support to modify the API_TAG_NUM_LIMIT configuration.
  --version
    optional    string    body    API version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateApiV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateApiV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_opt": {
      "app_code_auth_type": "DISABLE"
    },
    "auth_type": "IAM",
    "authorizer_id": "string",
    "backend_api": {
      "authorizer_id": "7f9dab147a414f35a19d158da62e5264",
      "enable_client_ssl": true,
      "remark": "描述",
      "req_method": "GET",
      "req_protocol": "HTTP",
      "req_uri": "/bechmark",
      "retry_count": "1",
      "timeout": 3000,
      "url_domain": "apig.example.com:7443",
      "version": "v1",
      "vpc_channel_info": {
        "cascade_flag": true,
        "ecs_id": "string",
        "ecs_name": "string",
        "vpc_channel_id": "7efb2b91155a4f6a9f45c5c95a6e4950",
        "vpc_channel_port": "string",
        "vpc_channel_proxy_host": "www.example.com"
      },
      "vpc_channel_status": 1
    },
    "backend_params": [
      {
        "location": "QUERY",
        "name": "backParamName",
        "origin": "REQUEST",
        "remark": "后端参数描述",
        "value": "paramName"
      }
    ],
    "backend_type": "HTTP",
    "body_remark": "API请求体描述",
    "content_type": "application/json",
    "cors": false,
    "domain_name": "string",
    "func_info": {
      "authorizer_id": "5b8cd3f06f004115aec69c58f57272c9",
      "function_urn": "'urn:fss:region01:73d69ae0cfcf460190522d06b60f05ad:function:default:auto_testfunc00000'",
      "invocation_type": "async",
      "remark": "描述信息",
      "timeout": 3000,
      "version": "latest"
    },
    "group_id": "b9be707660c5406394f8973e087bae20",
    "match_mode": "NORMAL",
    "mock_info": {
      "authorizer_id": "966bc52ccf824b088f2f3d14ac994194",
      "header": [
        {
          "key": "Content-Type",
          "remark": "remark1",
          "value": "application/json"
        }
      ],
      "remark": "描述信息",
      "result_content": "返回结果成功",
      "status_code": 200,
      "version": "v1"
    },
    "name": "api_name",
    "policy_functions": [
      {}
    ],
    "policy_https": [
      {}
    ],
    "policy_mocks": [
      {}
    ],
    "remark": "API描述",
    "req_method": "GET",
    "req_params": [
      {
        "default_value": "参数默认值",
        "enumerations": "string",
        "json_schema": "string",
        "location": "QUERY",
        "max_num": 0,
        "max_size": 0,
        "min_num": 0,
        "min_size": 0,
        "name": "paramName",
        "pass_through": 1,
        "regular": "string",
        "remark": "描述信息",
        "required": 1,
        "sample_value": "参数示例值",
        "type": "STRING",
        "valid_enable": 1
      }
    ],
    "req_protocol": "HTTP",
    "req_uri": "/test",
    "response_id": "string",
    "result_failure_sample": "失败返回示例",
    "result_normal_sample": "正常响应示例",
    "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
    "tag": "string",
    "tags": [
      {}
    ],
    "type": 1,
    "version": "v1"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "arrange_necessary": 2,
  "auth_opt": {
    "app_code_auth_type": "DISABLE"
  },
  "auth_type": "AUTHORIZER",
  "authorizer_id": "0d982c1ac3da493dae47627b6439fc5c",
  "backend_api": {
    "id": "1ce8fda3586d4371bd83c955df37e102",
    "register_time": "2020-07-31T12:42:51.325312721Z",
    "req_method": "GET",
    "req_protocol": "HTTP",
    "req_uri": "/benchmark",
    "status": 1,
    "timeout": 5000,
    "update_time": "2020-07-31T12:42:51.325312994Z",
    "url_domain": "10.10.10.156:12346",
    "vpc_channel_status": 2
  },
  "backend_params": [
    {
      "id": "709f0ea376b44aaf907aaaa37d8cce92",
      "location": "HEADER",
      "name": "backHeader",
      "origin": "REQUEST",
      "req_param_id": "8d993be96980415faa6b1fb2ebd647e0",
      "value": "header-demo"
    },
    {
      "id": "2f152d0fb54445039158d29c2a4f69ee",
      "location": "QUERY",
      "name": "backQuery",
      "origin": "REQUEST",
      "req_param_id": "57c8bf3c97ef40ee94eace95dff30014",
      "value": "query_demo"
    },
    {
      "id": "20142102c6aa4f3c97d5fd6ef4010ac2",
      "location": "HEADER",
      "name": "X-CONSTANT-HEADER",
      "origin": "CONSTANT",
      "remark": "constant_demo",
      "value": "demo"
    },
    {
      "id": "a1349c61016e4d999ca783a50bfeee2b",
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
  "group_version": "V1",
  "id": "5f918d104dc84480a75166ba99efff21",
  "match_mode": "NORMAL",
  "name": "Api_http",
  "register_time": "2020-07-31T12:42:51.314357035Z",
  "remark": "Web backend API",
  "req_method": "GET",
  "req_params": [
    {
      "id": "57c8bf3c97ef40ee94eace95dff30014",
      "location": "QUERY",
      "name": "query_demo",
      "pass_through": 1,
      "required": 1,
      "type": "STRING",
      "valid_enable": 2
    },
    {
      "id": "8d993be96980415faa6b1fb2ebd647e0",
      "location": "HEADER",
      "name": "header-demo",
      "pass_through": 1,
      "required": 2,
      "type": "STRING",
      "valid_enable": 2
    }
  ],
  "req_protocol": "HTTPS",
  "req_uri": "/test/http",
  "result_failure_sample": "Failure response example",
  "result_normal_sample": "Normal response example",
  "status": 1,
  "tags": [
    "webApi"
  ],
  "type": 1,
  "update_time": "2020-07-31T12:42:51.314357324Z",
  "version": "V0.0.1"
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
  "error_code": "APIG.3019",
  "error_msg": "The function URN does not exist"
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
