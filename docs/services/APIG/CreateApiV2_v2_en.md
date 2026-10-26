# CreateApiV2

This API is used to create an API. An API is an interface that encapsulates a set of service capabilities.





The definition of an API defines how the API is called by users and how APIG accesses the actual backend service requested by users. APIG supports four backend types: HTTP/HTTPS, gRPC, FunctionGraph, and Mock.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --ApiCreate
    required    object    body    -
  --ApiCreateBase
    required    object    body    -
  --auth_type
    required    string    body    API authentication mode. Options:
    - NONE
    - APP
    - IAM
    - AUTHORIZER: custom authentication. When auth_type is set to AUTHORIZER, the authorizer_id field is mandatory.
  --backend_type
    required    string    body    Backend type. Options:
    - HTTP: web backend
    - FUNCTION: FunctionGraph backend. When backend_type is set to FUNCTION, the func_info field is mandatory.
    - MOCK: mock backend. When backend_type is set to MOCK, the mock_info field is mandatory.
    - GRPC: gRPC backend.
  --group_id
    required    string    body    ID of the API group to which the API belongs.
  --name
    required    string    body    API name.
    
    
    
    It can contain 3 to 255 characters, starting with a letter or digit. Only letters, digits, and these special characters are allowed: -_./:()
  --req_method
    required    string    body    API request method. If the request protocol is set to GRPC, the request method is fixed to POST.
  --req_protocol
    required    string    body    API request protocol:
    - HTTP
    - HTTPS
    - BOTH: Both HTTP and HTTPS are supported.
    - GRPCS
  --req_uri
    required    string    body    Request address, which can contain request parameters enclosed with braces ({}). For example, /getUserInfo/{userId}. Special characters, such as asterisks (*), slashes (/), percent signs (%), hyphens (-), underscores (_), and periods (.), are allowed. It can contain a maximum of 512 characters and must comply with URI specifications.
    
    > The address must comply with the URI specifications.
  --type
    required    integer    body    API type.
    - 1: public API
    - 2: private API
  --auth_opt.app_code_auth_type
    optional    string    body    Indicates whether AppCode authentication is enabled. This parameter is valid only if auth_type is set to App. The default value is DISABLE.
    - DISABLE: AppCode authentication is disabled.
    - HEADER: AppCode authentication is enabled and the AppCode is located in the header.
  --authorizer_id
    optional    string    body    ID of the frontend custom authorizer
  --backend_api
    optional    object    body    -
  --backend_api.authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --backend_api.enable_client_ssl
    optional    boolean    body    Indicates whether to enable two-way authentication.
  --backend_api.enable_sm_channel
    optional    boolean    body    Indicates whether to enable SM cryptographic algorithms.
    
    This feature is only available if the gateway supports the SM cryptographic algorithms.
  --backend_api.member_group_url_infos.[N].member_group_id
    optional    string    body    ID of the backend server group.
  --backend_api.member_group_url_infos.[N].req_method
    optional    string    body    Request method.
  --backend_api.member_group_url_infos.[N].req_protocol
    optional    string    body    Request protocol.
  --backend_api.member_group_url_infos.[N].req_uri
    optional    string    body    Request address. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    > The address must comply with the URI specifications.
  --backend_api.remark
    optional    string    body    Description. It cannot exceed 255 characters.
  --backend_api.req_method
    optional    string    body    Request method. This is fixed to POST for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  --backend_api.req_protocol
    optional    string    body    Request protocol. You can select GRPC or GRPCS for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  --backend_api.req_uri
    optional    string    body    Request address. If vpc_channel_status is set to 1 or 2, this parameter is mandatory. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
    > The address must comply with the URI specifications.
    
    For the GRPC backend, the request address is fixed to /.
  --backend_api.retry_count
    optional    string    body    Number of retry attempts to request the backend service. The default value is –1. The value ranges from –1 to 10.
    
    –1 indicates that idempotent APIs will retry once and non-idempotent APIs will not retry. POST and PATCH are non-idempotent. GET, HEAD, PUT, OPTIONS, and DELETE are idempotent.
  --backend_api.timeout
    optional    integer    body    Timeout allowed for APIG to request the backend service. You can set the maximum timeout using the backend_timeout configuration item. The maximum value is 600,000.
    
    Unit: ms.
  --backend_api.url_domain
    optional    string    body    Address of the backend service. This parameter is required when no VPC channel is used.
    
    
    It consists of a domain name or IP address and a port number. Maximum length: 255 characters. It must be in the format "Host name:Port number", for example, apig.example.com:7443. If the port number is not specified, the default HTTPS port 443 or the default HTTP port 80 is used.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --backend_api.version
    optional    string    body    Web backend version, which can contain a maximum of 16 characters.
  --backend_api.vpc_channel_info.vpc_channel_id
    optional    string    body    VPC channel ID.
  --backend_api.vpc_channel_info.vpc_channel_proxy_host
    optional    string    body    Proxy host.
  --backend_api.vpc_channel_status
    optional    integer    body    Workload type.
    - 1: VPC channel with single server group
    - 2: No VPC channel
    - 3: livedata (not supported currently)
    - 4: VPC channel with multiple server groups
  --backend_params.[N].location
    optional    string    body    Parameter location. The value can be PATH, QUERY, or HEADER.
  --backend_params.[N].name
    optional    string    body    Parameter name.
    
    The parameter name must start with a letter and can only contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --backend_params.[N].origin
    optional    string    body    Parameter type.
      - REQUEST: backend parameter
      - CONSTANT: constant parameter
      - SYSTEM: system parameter
  --backend_params.[N].remark
    optional    string    body    Description, which can contain a maximum of 255 characters.
  --backend_params.[N].value
    optional    string    body    Parameter value with a maximum of 255 characters.
    If the origin type is REQUEST, the value of this parameter is the parameter name in req_params.
    
    If the origin type is CONSTANT, the value is a constant.
    
    If the origin type is SYSTEM, the value is a system parameter name. System parameters include gateway parameters, frontend authentication parameters, and backend authentication parameters. You can set the frontend or backend authentication parameters after enabling custom frontend or backend authentication.
    
    The gateway parameters are as follows:
    - $context.sourceIp: source IP address of the API caller
    - $context.stage: deployment environment in which the API is called
    - $context.apiId: API ID
    - $context.appId: ID of the app used by the API caller
    - $context.requestId: request ID generated when the API is called.
    - $context.serverAddr: address of the gateway server
    - $context.serverName: name of the gateway server
    - $context.handleTime: processing time of the API request
    - $context.providerAppId: ID of the app used by the API owner (not supported)
    - $context.member_group_name: name of the server group to which the backend server belongs
    - $context.member_group_id: ID of the server group to which the backend server belongs
    
    Frontend authentication parameter: prefixed with "$context.authorizer.frontend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.frontend.aaa".
    
    Backend authentication parameter: prefixed with "$context.authorizer.backend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.backend.aaa".
  --body_remark
    optional    string    body    API request body, which can be an example request body, media type, or parameters. Ensure that the request body does not exceed 20,480 characters.
  --content_type
    optional    string    body    Request content type:
    
    application/json
    application/xml
    multipart/form-data
    text/plain
  --cors
    optional    boolean    body    Indicates whether CORS is supported.
    - TRUE: supported
    - FALSE: not supported
  --domain_name
    optional    string    body    Custom domain name bound to the API.
    
    Currently, this parameter is not supported.
  --func_info.alias_urn
    optional    string    body    Function alias URN.
     
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  --func_info.authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --func_info.function_urn
    optional    string    body    Function URN.
  --func_info.invocation_type
    optional    string    body    Invocation mode.
    - async: asynchronous
    - sync: synchronous
  --func_info.network_type
    optional    string    body    Function network architecture.
    - V1: non-VPC
    - V2: VPC
  --func_info.remark
    optional    string    body    Description. It cannot exceed 255 characters.
  --func_info.req_protocol
    optional    string    body    Backend request protocol of a function. The value can be HTTPS (default) or GRPCS (available when the frontend request protocol is GRPCS).
  --func_info.timeout
    optional    integer    body    Timeout allowed for APIG to request the backend service. If the function network architecture is set to V1, the maximum timeout is 60,000. If the network architecture is set to V2, the maximum timeout is 600,000 and can be modified by using the gateway parameter backend_timeout.
    
    
    
    Unit: ms.
  --func_info.version
    optional    string    body    Function version.
     
    If both a function alias URN and version are passed, only the alias URN will be used.
  --is_send_fg_body_base64
    optional    boolean    body    Specifies whether to perform Base64 encoding on the body for interaction with FunctionGraph. The body does not need to be encoded using Base64 only when content_type is set to application/json. 
    Application scenario: 
    - Custom authentication
    - Bound circuit breaker plug-in with FunctionGraph backend downgrade policy
    - APIs with FunctionGraph backend
  --match_mode
    optional    string    body    API matching mode:
    - SWA: Prefix match
    - NORMAL: Exact match
    Default value: NORMAL
  --mock_info.authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --mock_info.remark
    optional    string    body    Description. It cannot exceed 255 characters.
  --mock_info.result_content
    optional    string    body    Response.
  --mock_info.version
    optional    string    body    Function version. It cannot exceed 64 characters.
  --policy_functions.[N]
    optional    object    body    FunctionGraph backend policies.
  --policy_functions.[N].alias_urn
    optional    string    body    Function alias URN.
     
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  --policy_functions.[N].authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --policy_functions.[N].backend_params.[N].location
    optional    string    body    Parameter location. The value can be PATH, QUERY, or HEADER.
  --policy_functions.[N].backend_params.[N].name
    optional    string    body    Parameter name.
    
    The parameter name must start with a letter and can only contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --policy_functions.[N].backend_params.[N].origin
    optional    string    body    Parameter type.
      - REQUEST: backend parameter
      - CONSTANT: constant parameter
      - SYSTEM: system parameter
  --policy_functions.[N].backend_params.[N].remark
    optional    string    body    Description, which can contain a maximum of 255 characters.
  --policy_functions.[N].backend_params.[N].value
    optional    string    body    Parameter value with a maximum of 255 characters.
    If the origin type is REQUEST, the value of this parameter is the parameter name in req_params.
    
    If the origin type is CONSTANT, the value is a constant.
    
    If the origin type is SYSTEM, the value is a system parameter name. System parameters include gateway parameters, frontend authentication parameters, and backend authentication parameters. You can set the frontend or backend authentication parameters after enabling custom frontend or backend authentication.
    
    The gateway parameters are as follows:
    - $context.sourceIp: source IP address of the API caller
    - $context.stage: deployment environment in which the API is called
    - $context.apiId: API ID
    - $context.appId: ID of the app used by the API caller
    - $context.requestId: request ID generated when the API is called.
    - $context.serverAddr: address of the gateway server
    - $context.serverName: name of the gateway server
    - $context.handleTime: processing time of the API request
    - $context.providerAppId: ID of the app used by the API owner (not supported)
    - $context.member_group_name: name of the server group to which the backend server belongs
    - $context.member_group_id: ID of the server group to which the backend server belongs
    
    Frontend authentication parameter: prefixed with "$context.authorizer.frontend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.frontend.aaa".
    
    Backend authentication parameter: prefixed with "$context.authorizer.backend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.backend.aaa".
  --policy_functions.[N].conditions.[N].condition_origin
    optional    string    body    Policy type
    
    
    
     - param: parameter
    
    
    
     - source: source IP address
    
    
    
     - system: system parameter - gateway built-in parameter
    
    
    
     - cookie: COOKIE parameter
    
    
    
     - frontend_authorizer: system parameter - frontend authentication parameter
  --policy_functions.[N].conditions.[N].condition_type
    optional    string    body    Policy condition.
    - exact: Exact match
    - enum: Enumeration
    - pattern: Regular expression
    
    This parameter is required when the policy type is param, system, cookie, or frontend_authorizer.
  --policy_functions.[N].conditions.[N].condition_value
    optional    string    body    Policy value.
  --policy_functions.[N].conditions.[N].cookie_param_name
    optional    string    body    COOKIE parameter name. This parameter is required if the policy type is cookie.
  --policy_functions.[N].conditions.[N].frontend_authorizer_param_name
    optional    string    body    System parameter: frontend authentication parameter name. This parameter is mandatory when the policy type is frontend_authorizer. The frontend authentication parameter name is prefixed with $context.authorizer.frontend. For example, if the frontend authentication parameter name is user_name, the name with the prefix will be $context.authorizer.frontend.user_name.
  --policy_functions.[N].conditions.[N].mapped_param_location
    optional    string    body    Location of a parameter generated after orchestration. This parameter is mandatory when condition_origin is set to orchestration. This location must exist in the orchestration rule bound to the API.
  --policy_functions.[N].conditions.[N].mapped_param_name
    optional    string    body    Name of a parameter generated after orchestration. This parameter is mandatory when condition_origin is set to orchestration. The generated parameter name must exist in the orchestration rule bound to the API.
  --policy_functions.[N].conditions.[N].req_param_name
    optional    string    body    Input parameter name. This parameter is required if the policy type is param.
  --policy_functions.[N].conditions.[N].sys_param_name
    optional    string    body    Name of a built-in gateway parameter. This parameter is required if the policy type is system. The following parameters are supported: 
    
    
    
    - req_path: request path. For example, /a/b.
    
    
    
    - req_method: request method. For example, GET.
    
    
    
    - reqPath: request path, which is discarded. For example, /a/b.
    
    
    
    - reqMethod: request method, which is discarded. For example, GET.
  --policy_functions.[N].effect_mode
    optional    string    body    Effective mode of the backend policy.
    - ALL: All conditions are met.
    - ANY: Any condition is met.
  --policy_functions.[N].function_urn
    optional    string    body    Function URN.
  --policy_functions.[N].invocation_type
    optional    string    body    Invocation mode.
    - async: asynchronous
    - sync: synchronous
  --policy_functions.[N].name
    optional    string    body    Backend name. It must start with a letter and can contain letters, digits, and underscores (_).
  --policy_functions.[N].network_type
    optional    string    body    Function network architecture.
    - V1: non-VPC
    - V2: VPC
  --policy_functions.[N].req_protocol
    optional    string    body    Backend request protocol of a function. The value can be HTTPS (default) or GRPCS (available when the frontend request protocol is GRPCS).
  --policy_functions.[N].timeout
    optional    integer    body    Timeout allowed for APIG to request the backend service. If the function network architecture is set to V1, the maximum timeout is 60,000. If the network architecture is set to V2, the maximum timeout is 600,000 and can be modified by using the gateway parameter backend_timeout.
    
    
    
    Unit: ms.
  --policy_functions.[N].version
    optional    string    body    Function version.
     
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  --policy_https.[N]
    optional    object    body    Web backend policies.
  --policy_https.[N].authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --policy_https.[N].backend_params.[N].location
    optional    string    body    Parameter location. The value can be PATH, QUERY, or HEADER.
  --policy_https.[N].backend_params.[N].name
    optional    string    body    Parameter name.
    
    The parameter name must start with a letter and can only contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --policy_https.[N].backend_params.[N].origin
    optional    string    body    Parameter type.
      - REQUEST: backend parameter
      - CONSTANT: constant parameter
      - SYSTEM: system parameter
  --policy_https.[N].backend_params.[N].remark
    optional    string    body    Description, which can contain a maximum of 255 characters.
  --policy_https.[N].backend_params.[N].value
    optional    string    body    Parameter value with a maximum of 255 characters.
    If the origin type is REQUEST, the value of this parameter is the parameter name in req_params.
    
    If the origin type is CONSTANT, the value is a constant.
    
    If the origin type is SYSTEM, the value is a system parameter name. System parameters include gateway parameters, frontend authentication parameters, and backend authentication parameters. You can set the frontend or backend authentication parameters after enabling custom frontend or backend authentication.
    
    The gateway parameters are as follows:
    - $context.sourceIp: source IP address of the API caller
    - $context.stage: deployment environment in which the API is called
    - $context.apiId: API ID
    - $context.appId: ID of the app used by the API caller
    - $context.requestId: request ID generated when the API is called.
    - $context.serverAddr: address of the gateway server
    - $context.serverName: name of the gateway server
    - $context.handleTime: processing time of the API request
    - $context.providerAppId: ID of the app used by the API owner (not supported)
    - $context.member_group_name: name of the server group to which the backend server belongs
    - $context.member_group_id: ID of the server group to which the backend server belongs
    
    Frontend authentication parameter: prefixed with "$context.authorizer.frontend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.frontend.aaa".
    
    Backend authentication parameter: prefixed with "$context.authorizer.backend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.backend.aaa".
  --policy_https.[N].conditions.[N].condition_origin
    optional    string    body    Policy type
    
    
    
     - param: parameter
    
    
    
     - source: source IP address
    
    
    
     - system: system parameter - gateway built-in parameter
    
    
    
     - cookie: COOKIE parameter
    
    
    
     - frontend_authorizer: system parameter - frontend authentication parameter
  --policy_https.[N].conditions.[N].condition_type
    optional    string    body    Policy condition.
    - exact: Exact match
    - enum: Enumeration
    - pattern: Regular expression
    
    This parameter is required when the policy type is param, system, cookie, or frontend_authorizer.
  --policy_https.[N].conditions.[N].condition_value
    optional    string    body    Policy value.
  --policy_https.[N].conditions.[N].cookie_param_name
    optional    string    body    COOKIE parameter name. This parameter is required if the policy type is cookie.
  --policy_https.[N].conditions.[N].frontend_authorizer_param_name
    optional    string    body    System parameter: frontend authentication parameter name. This parameter is mandatory when the policy type is frontend_authorizer. The frontend authentication parameter name is prefixed with $context.authorizer.frontend. For example, if the frontend authentication parameter name is user_name, the name with the prefix will be $context.authorizer.frontend.user_name.
  --policy_https.[N].conditions.[N].mapped_param_location
    optional    string    body    Location of a parameter generated after orchestration. This parameter is mandatory when condition_origin is set to orchestration. This location must exist in the orchestration rule bound to the API.
  --policy_https.[N].conditions.[N].mapped_param_name
    optional    string    body    Name of a parameter generated after orchestration. This parameter is mandatory when condition_origin is set to orchestration. The generated parameter name must exist in the orchestration rule bound to the API.
  --policy_https.[N].conditions.[N].req_param_name
    optional    string    body    Input parameter name. This parameter is required if the policy type is param.
  --policy_https.[N].conditions.[N].sys_param_name
    optional    string    body    Name of a built-in gateway parameter. This parameter is required if the policy type is system. The following parameters are supported: 
    
    
    
    - req_path: request path. For example, /a/b.
    
    
    
    - req_method: request method. For example, GET.
    
    
    
    - reqPath: request path, which is discarded. For example, /a/b.
    
    
    
    - reqMethod: request method, which is discarded. For example, GET.
  --policy_https.[N].effect_mode
    optional    string    body    Effective mode of the backend policy.
    - ALL: All conditions are met.
    - ANY: Any condition is met.
  --policy_https.[N].enable_sm_channel
    optional    boolean    body    Indicates whether to enable SM cryptographic algorithms.
    
    This feature is only available if the gateway supports the SM cryptographic algorithms.
  --policy_https.[N].member_group_url_infos.[N].member_group_id
    optional    string    body    ID of the backend server group.
  --policy_https.[N].member_group_url_infos.[N].req_method
    optional    string    body    Request method.
  --policy_https.[N].member_group_url_infos.[N].req_protocol
    optional    string    body    Request protocol.
  --policy_https.[N].member_group_url_infos.[N].req_uri
    optional    string    body    Request address. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    > The address must comply with the URI specifications.
  --policy_https.[N].name
    optional    string    body    Backend name. It must start with a letter and can contain letters, digits, and underscores (_).
  --policy_https.[N].req_method
    optional    string    body    Request method. Options include GET, POST, PUT, DELETE, HEAD, PATCH, OPTIONS, and ANY. This is fixed to POST for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  --policy_https.[N].req_protocol
    optional    string    body    Request protocol. Options include HTTP, HTTPS, GRPC, or GRPCS. You can select GRPC or GRPCS for the GRPC backend. If vpc_channel_status is set to 1 or 2, this parameter is mandatory.
  --policy_https.[N].req_uri
    optional    string    body    Request address. If vpc_channel_status is set to 1 or 2, this parameter is mandatory. The request path can contain a maximum of 512 characters with request parameters enclosed in braces ({}), for example, /getUserInfo/{userId}, and these special characters: */%-_. It can contain a maximum of 512 characters and must comply with the URI specifications.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
    > The address must comply with the URI specifications.
    
    For the GRPC backend, the request address is fixed to /.
  --policy_https.[N].retry_count
    optional    string    body    Number of retry attempts to request the backend service. The default value is –1. The value ranges from –1 to 10.
    
    –1 indicates that idempotent APIs will retry once and non-idempotent APIs will not retry. POST and PATCH are non-idempotent. GET, HEAD, PUT, OPTIONS, and DELETE are idempotent.
  --policy_https.[N].timeout
    optional    integer    body    Timeout allowed for APIG to request the backend service. You can set the maximum timeout using the backend_timeout configuration item. The maximum value is 600,000.
    
    Unit: ms.
  --policy_https.[N].url_domain
    optional    string    body    Endpoint of the policy backend.
    
    An endpoint consists of a domain name or IP address and a port number, with not more than 255 characters. It must be in the format "Domain name:Port number", for example, apig.example.com:7443. If the port number is not specified, the default HTTPS port 443
    or the default HTTP port 80 is used.
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --policy_https.[N].vpc_channel_info.vpc_channel_id
    optional    string    body    VPC channel ID.
  --policy_https.[N].vpc_channel_info.vpc_channel_proxy_host
    optional    string    body    Proxy host.
  --policy_https.[N].vpc_channel_status
    optional    integer    body    Workload type.
    - 1: VPC channel with single server group
    - 2: No VPC channel
    - 3: livedata (not supported currently)
    - 4: VPC channel with multiple server groups
  --policy_mocks.[N]
    optional    object    body    Mock backend policies.
  --policy_mocks.[N].authorizer_id
    optional    string    body    Backend custom authorizer ID.
  --policy_mocks.[N].backend_params.[N].location
    optional    string    body    Parameter location. The value can be PATH, QUERY, or HEADER.
  --policy_mocks.[N].backend_params.[N].name
    optional    string    body    Parameter name.
    
    The parameter name must start with a letter and can only contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --policy_mocks.[N].backend_params.[N].origin
    optional    string    body    Parameter type.
      - REQUEST: backend parameter
      - CONSTANT: constant parameter
      - SYSTEM: system parameter
  --policy_mocks.[N].backend_params.[N].remark
    optional    string    body    Description, which can contain a maximum of 255 characters.
  --policy_mocks.[N].backend_params.[N].value
    optional    string    body    Parameter value with a maximum of 255 characters.
    If the origin type is REQUEST, the value of this parameter is the parameter name in req_params.
    
    If the origin type is CONSTANT, the value is a constant.
    
    If the origin type is SYSTEM, the value is a system parameter name. System parameters include gateway parameters, frontend authentication parameters, and backend authentication parameters. You can set the frontend or backend authentication parameters after enabling custom frontend or backend authentication.
    
    The gateway parameters are as follows:
    - $context.sourceIp: source IP address of the API caller
    - $context.stage: deployment environment in which the API is called
    - $context.apiId: API ID
    - $context.appId: ID of the app used by the API caller
    - $context.requestId: request ID generated when the API is called.
    - $context.serverAddr: address of the gateway server
    - $context.serverName: name of the gateway server
    - $context.handleTime: processing time of the API request
    - $context.providerAppId: ID of the app used by the API owner (not supported)
    - $context.member_group_name: name of the server group to which the backend server belongs
    - $context.member_group_id: ID of the server group to which the backend server belongs
    
    Frontend authentication parameter: prefixed with "$context.authorizer.frontend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.frontend.aaa".
    
    Backend authentication parameter: prefixed with "$context.authorizer.backend.". For example, to return "aaa" upon successful custom authentication, set this parameter to "$context.authorizer.backend.aaa".
  --policy_mocks.[N].conditions.[N].condition_origin
    optional    string    body    Policy type
    
    
    
     - param: parameter
    
    
    
     - source: source IP address
    
    
    
     - system: system parameter - gateway built-in parameter
    
    
    
     - cookie: COOKIE parameter
    
    
    
     - frontend_authorizer: system parameter - frontend authentication parameter
  --policy_mocks.[N].conditions.[N].condition_type
    optional    string    body    Policy condition.
    - exact: Exact match
    - enum: Enumeration
    - pattern: Regular expression
    
    This parameter is required when the policy type is param, system, cookie, or frontend_authorizer.
  --policy_mocks.[N].conditions.[N].condition_value
    optional    string    body    Policy value.
  --policy_mocks.[N].conditions.[N].cookie_param_name
    optional    string    body    COOKIE parameter name. This parameter is required if the policy type is cookie.
  --policy_mocks.[N].conditions.[N].frontend_authorizer_param_name
    optional    string    body    System parameter: frontend authentication parameter name. This parameter is mandatory when the policy type is frontend_authorizer. The frontend authentication parameter name is prefixed with $context.authorizer.frontend. For example, if the frontend authentication parameter name is user_name, the name with the prefix will be $context.authorizer.frontend.user_name.
  --policy_mocks.[N].conditions.[N].mapped_param_location
    optional    string    body    Location of a parameter generated after orchestration. This parameter is mandatory when condition_origin is set to orchestration. This location must exist in the orchestration rule bound to the API.
  --policy_mocks.[N].conditions.[N].mapped_param_name
    optional    string    body    Name of a parameter generated after orchestration. This parameter is mandatory when condition_origin is set to orchestration. The generated parameter name must exist in the orchestration rule bound to the API.
  --policy_mocks.[N].conditions.[N].req_param_name
    optional    string    body    Input parameter name. This parameter is required if the policy type is param.
  --policy_mocks.[N].conditions.[N].sys_param_name
    optional    string    body    Name of a built-in gateway parameter. This parameter is required if the policy type is system. The following parameters are supported: 
    
    
    
    - req_path: request path. For example, /a/b.
    
    
    
    - req_method: request method. For example, GET.
    
    
    
    - reqPath: request path, which is discarded. For example, /a/b.
    
    
    
    - reqMethod: request method, which is discarded. For example, GET.
  --policy_mocks.[N].effect_mode
    optional    string    body    Effective mode of the backend policy.
    - ALL: All conditions are met.
    - ANY: Any condition is met.
  --policy_mocks.[N].name
    optional    string    body    Backend name. It must start with a letter and can contain letters, digits, and underscores (_).
  --policy_mocks.[N].result_content
    optional    string    body    Response.
  --remark
    optional    string    body    API description. It cannot exceed 255 characters.
  --req_params.[N].default_value
    optional    string    body    Default value.
  --req_params.[N].enumerations
    optional    string    body    Enumerated value.
  --req_params.[N].json_schema
    optional    string    body    JSON validation rule.
    
    Currently, this parameter is not supported.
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
    
    The parameter name can contain 1 to 32 characters and must start with a letter. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  --req_params.[N].orchestrations.[N]
    optional    array<string>    body    Request parameter orchestration rules are prioritized in the same sequence as the list.
    The none_value rule in a rule list has the highest priority. A maximum of one none_value rule can be bound.
    The default rule in a rule list has the lowest priority. A maximum of one default rule can be bound.
    The preprocessing orchestration rule cannot be used as the last orchestration rule except the default rule.
    Only one parameter of each API can be bound with unique orchestration rules. The number of orchestration rules that can be bound is limited by quota. For details, see "Notes and Constraints" in APIG Service Overview.
  --req_params.[N].pass_through
    optional    integer    body    Indicates whether to transparently transfer the parameter.
    1: yes
    2: no
  --req_params.[N].regular
    optional    string    body    Regular expression validation rule.
    
    Currently, this parameter is not supported.
  --req_params.[N].remark
    optional    string    body    Description. It cannot exceed 255 characters.
  --req_params.[N].required
    optional    integer    body    Indicates whether the parameter is required.
    1: yes
    2: no
    
    The value of this parameter is 1 if Location is set to PATH, and 2 if Location is set to another value.
  --req_params.[N].sample_value
    optional    string    body    Example value.
  --req_params.[N].type
    optional    string    body    Parameter type.
    - STRING: string type
    - NUMBER: number type
  --req_params.[N].valid_enable
    optional    integer    body    Indicates whether validity check is enabled.
    - 1: enabled
    - 2: disabled
  --response_id
    optional    string    body    Group response ID.
  --result_failure_sample
    optional    string    body    Example response for a failed request. Ensure that the response does not exceed 20,480 characters.
     
    
    This is unavailable if the request protocol is set to GRPC.
  --result_normal_sample
    optional    string    body    Example response for a successful request. Ensure that the response does not exceed 20,480 characters.
     
    
    This is unavailable if the request protocol is set to GRPC.
  --roma_app_id
    optional    string    body    Integration application ID.
    
    Currently, this parameter is not supported.
  --sampling_param
    optional    string    body    Sampling parameter. 
    - When sampling by percentage, the value of this parameter is an integer ranging from 0 to 100. The default value is 100, which indicates all requests are sampled. It is recommended that align the value with the backend sampling percentage.
  --sampling_strategy
    optional    string    body    Sampling policy. This parameter is mandatory when tracing is enabled. 
    - RATE: sampling by percentage
  --tag
    optional    string    body    Tag.
    
    This field will be deprecated. You can use the tags field instead.
  --tags.[N]
    optional    array<string>    body    Tag. Use letters, digits, and special characters (-*#%.:_) and start with a letter. By default, 10 tags are supported. To increase the quota, contact technical support to modify the API_TAG_NUM_LIMIT configuration.
  --trace_enabled
    optional    boolean    body    Whether to enable tracing. By default, it is disabled.
  --version
    optional    string    body    API version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateApiV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateApiV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ApiCreate": "value",
    "ApiCreateBase": "value",
    "auth_opt": {
      "app_code_auth_type": "value"
    },
    "auth_type": "value",
    "authorizer_id": "value",
    "backend_api": {
      "authorizer_id": "value",
      "enable_client_ssl": true,
      "enable_sm_channel": true,
      "member_group_url_infos": [
        {
          "member_group_id": "value",
          "req_method": "value",
          "req_protocol": "value",
          "req_uri": "value"
        }
      ],
      "remark": "value",
      "req_method": "value",
      "req_protocol": "value",
      "req_uri": "value",
      "retry_count": "value",
      "timeout": 1,
      "url_domain": "value",
      "version": "value",
      "vpc_channel_info": {
        "vpc_channel_id": "value",
        "vpc_channel_proxy_host": "value"
      },
      "vpc_channel_status": 1
    },
    "backend_params": [
      {
        "location": "value",
        "name": "value",
        "origin": "value",
        "remark": "value",
        "value": "value"
      }
    ],
    "backend_type": "value",
    "body_remark": "value",
    "content_type": "value",
    "cors": true,
    "domain_name": "value",
    "func_info": {
      "alias_urn": "value",
      "authorizer_id": "value",
      "function_urn": "value",
      "invocation_type": "value",
      "network_type": "value",
      "remark": "value",
      "req_protocol": "value",
      "timeout": 1,
      "version": "value"
    },
    "group_id": "value",
    "is_send_fg_body_base64": true,
    "match_mode": "value",
    "mock_info": {
      "authorizer_id": "value",
      "remark": "value",
      "result_content": "value",
      "version": "value"
    },
    "name": "value",
    "policy_functions": [
      {
        "alias_urn": "value",
        "authorizer_id": "value",
        "backend_params": [
          {
            "location": "value",
            "name": "value",
            "origin": "value",
            "remark": "value",
            "value": "value"
          }
        ],
        "conditions": [
          {
            "condition_origin": "value",
            "condition_type": "value",
            "condition_value": "value",
            "cookie_param_name": "value",
            "frontend_authorizer_param_name": "value",
            "mapped_param_location": "value",
            "mapped_param_name": "value",
            "req_param_name": "value",
            "sys_param_name": "value"
          }
        ],
        "effect_mode": "value",
        "function_urn": "value",
        "invocation_type": "value",
        "name": "value",
        "network_type": "value",
        "req_protocol": "value",
        "timeout": 1,
        "version": "value"
      }
    ],
    "policy_https": [
      {
        "authorizer_id": "value",
        "backend_params": [
          {
            "location": "value",
            "name": "value",
            "origin": "value",
            "remark": "value",
            "value": "value"
          }
        ],
        "conditions": [
          {
            "condition_origin": "value",
            "condition_type": "value",
            "condition_value": "value",
            "cookie_param_name": "value",
            "frontend_authorizer_param_name": "value",
            "mapped_param_location": "value",
            "mapped_param_name": "value",
            "req_param_name": "value",
            "sys_param_name": "value"
          }
        ],
        "effect_mode": "value",
        "enable_sm_channel": true,
        "member_group_url_infos": [
          {
            "member_group_id": "value",
            "req_method": "value",
            "req_protocol": "value",
            "req_uri": "value"
          }
        ],
        "name": "value",
        "req_method": "value",
        "req_protocol": "value",
        "req_uri": "value",
        "retry_count": "value",
        "timeout": 1,
        "url_domain": "value",
        "vpc_channel_info": {
          "vpc_channel_id": "value",
          "vpc_channel_proxy_host": "value"
        },
        "vpc_channel_status": 1
      }
    ],
    "policy_mocks": [
      {
        "authorizer_id": "value",
        "backend_params": [
          {
            "location": "value",
            "name": "value",
            "origin": "value",
            "remark": "value",
            "value": "value"
          }
        ],
        "conditions": [
          {
            "condition_origin": "value",
            "condition_type": "value",
            "condition_value": "value",
            "cookie_param_name": "value",
            "frontend_authorizer_param_name": "value",
            "mapped_param_location": "value",
            "mapped_param_name": "value",
            "req_param_name": "value",
            "sys_param_name": "value"
          }
        ],
        "effect_mode": "value",
        "name": "value",
        "result_content": "value"
      }
    ],
    "remark": "value",
    "req_method": "value",
    "req_params": [
      {
        "default_value": "value",
        "enumerations": "value",
        "json_schema": "value",
        "location": "value",
        "max_num": 1,
        "max_size": 1,
        "min_num": 1,
        "min_size": 1,
        "name": "value",
        "orchestrations": [
          {}
        ],
        "pass_through": 1,
        "regular": "value",
        "remark": "value",
        "required": 1,
        "sample_value": "value",
        "type": "value",
        "valid_enable": 1
      }
    ],
    "req_protocol": "value",
    "req_uri": "value",
    "response_id": "value",
    "result_failure_sample": "value",
    "result_normal_sample": "value",
    "roma_app_id": "value",
    "sampling_param": "value",
    "sampling_strategy": "value",
    "tag": "value",
    "tags": [
      {}
    ],
    "trace_enabled": true,
    "type": 1,
    "version": "value"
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
hcloud APIG CreateApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
    "retry_count": "-1",
    "status": 1,
    "timeout": 5000,
    "update_time": "2020-07-31T12:42:51.325312994Z",
    "url_domain": "xxx.xxx.xxx.xxx:12346",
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
      "remark": "App ID of the API caller",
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
  "response_id": "981e6c8f847f47199a9faf4409b751a5",
  "result_failure_sample": "Example failure response",
  "result_normal_sample": "Example success response",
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
