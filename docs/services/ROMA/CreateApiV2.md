# CreateApiV2

添加一个API，API即一个服务接口，具体的服务能力。
API分为两部分，第一部分为面向API使用者的API接口，定义了使用者如何调用这个API。第二部分面向API提供者，由API提供者定义这个API的真实的后端情况，定义了[ROMA Connect](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[ROMA Site](tag:Site)如何去访问真实的后端服务。API的真实后端服务目前支持的类型：传统的HTTP/HTTPS形式的web后端、[函数工作流、](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)MOCK。


- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --auth_type
    required    string    body    API的认证方式[，site暂不支持IAM认证。](tag:Site)
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  --backend_type
    required    string    body    后端类型[，site暂不支持函数工作流。](tag:Site)
    - HTTP：web后端
    - FUNCTION：函数工作流
    - MOCK：模拟的后端
    
    仅控制默认后端类型，策略后端不受此字段控制
  --group_id
    required    string    body    API所属的分组编号
  --name
    required    string    body    API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头。
    > 中文字符必须为UTF-8或者unicode编码。
  --req_method
    required    string    body    API的请求方式
  --req_protocol
    required    string    body    API的请求协议
    - HTTP
    - HTTPS
    - BOTH：同时支持HTTP和HTTPS
  --req_uri
    required    string    body    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ .等特殊字符，总长度不超过512，且满足URI规范。
    
    /apic/health_check为服务集成预置的健康检查路径，当req_method=GET时不支持req_uri=/apic/health_check。
    
    > 需要服从URI规范。
  --type
    required    integer    body    API类型[，该参数暂未使用](tag:hcs,hcs_sm,fcs)
    - 1：公有API
    - 2：私有API
  --auth_opt.app_code_auth_type
    optional    string    body    AppCode简易认证类型，仅在auth_type为APP时生效，默认为DISABLE：
    - DISABLE：不开启简易认证
    - HEADER：开启简易认证且AppCode位置在HEADER
  --authorizer_id
    optional    string    body    前端自定义认证对象的ID
  --backend_api.authorizer_id
    optional    string    body    后端自定义认证对象的ID
  --backend_api.enable_client_ssl
    optional    boolean    body    是否开启双向认证
  --backend_api.remark
    optional    string    body    描述。
    > 中文字符必须为UTF-8或者unicode编码。
  --backend_api.req_method
    optional    string    body    请求方式
  --backend_api.req_protocol
    optional    string    body    请求协议
  --backend_api.req_uri
    optional    string    body    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ .等特殊字符，总长度不超过512，且满足URI规范。
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    
    > 需要服从URI规范。
  --backend_api.retry_count
    optional    string    body    服务集成请求后端服务的重试次数，默认为-1，范围[-1,10]
  --backend_api.timeout
    optional    integer    body    服务集成请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000
    
    单位：毫秒。
  --backend_api.url_domain
    optional    string    body    后端服务的地址。不使用vpc通道时,url_domain为必填。
    
    
    由主机（IP或域名）和端口号组成，总长度不超过255。格式为主机:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443，HTTP默认端口号为80。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、下划线、中划线组成，且只能以英文开头
  --backend_api.version
    optional    string    body    web后端版本，字符长度不超过16
  --backend_api.vpc_channel_info.cascade_flag
    optional    boolean    body    是否使用级联方式
    
    暂不支持
  --backend_api.vpc_channel_info.ecs_id
    optional    string    body    云服务器ID
  --backend_api.vpc_channel_info.ecs_name
    optional    string    body    云服务器名称
  --backend_api.vpc_channel_info.vpc_channel_id
    optional    string    body    VPC通道编号
  --backend_api.vpc_channel_info.vpc_channel_port
    optional    integer    body    VPC通道端口
  --backend_api.vpc_channel_info.vpc_channel_proxy_host
    optional    string    body    代理主机
  --backend_api.vpc_channel_status
    optional    integer    body    是否使用VPC通道
    - 1：使用VPC通道
    - 2：不使用VPC通道
  --backend_params.[N].location
    optional    string    body    参数位置：PATH、QUERY、HEADER
  --backend_params.[N].name
    optional    string    body    参数名称。
    字符串由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --backend_params.[N].origin
    optional    string    body    参数类别：REQUEST、CONSTANT、SYSTEM
  --backend_params.[N].remark
    optional    string    body    描述。
    > 中文字符必须为UTF-8或者unicode编码。
  --backend_params.[N].value
    optional    string    body    参数值。字符长度不超过255
    origin类别为REQUEST时，此字段值为req_params中的参数名称；
    
    origin类别为CONSTANT时，此字段值为参数真正的值；
    
    origin类别为SYSTEM时，此字段值为系统参数名称，系统参数分为网关内置参数、前端认证参数和后端认证参数，当api前端安全认证方式为自定义认证时，可以填写前端认证参数，当api开启后端认证时，可以填写后端认证参数。
    
    网关内置参数取值及对应含义：
    - $context.sourceIp：API调用者的源地址
    - $context.stage：API调用的部署环境
    - $context.apiName: API的名称
    - $context.apiId：API的ID
    - $context.appName: API调用者的APP对象名称
    - $context.appId：API调用者的APP对象ID
    - $context.requestId：当次API调用生成跟踪ID
    - $context.serverAddr：网关的服务器地址
    - $context.serverName：网关的服务器名称
    - $context.handleTime：本次API调用的处理时间
    - $context.providerAppId：API拥有者的应用对象ID，暂不支持使用
    - $context.clientCertCN：开启客户端认证时，本次API调用携带的客户端证书CN
    
    前端认证参数取值：以“$context.authorizer.frontend.”为前缀，如希望自定义认证校验通过返回的参数为aaa，那么此字段填写为$context.authorizer.frontend.aaa
    
    后端认证参数取值：以“$context.authorizer.backend.”为前缀，如希望自定义认证校验通过返回的参数为aaa，那么此字段填写为$context.authorizer.backend.aaa
  --body_remark
    optional    string    body    API请求体描述，可以是请求体示例、媒体类型、参数等信息。
    > 中文字符必须为UTF-8或者unicode编码。
  --content_type
    optional    string    body    请求内容格式类型：
    
    application/json
    application/xml
    multipart/form-data
    text/plain
  --cors
    optional    boolean    body    是否支持跨域
    - TRUE：支持
    - FALSE：不支持
  --domain_name
    optional    string    body    API绑定的自定义域名，使用自定义域名时roma_app_id字段必填。
  --func_info.alias_urn
    optional    string    body    函数别名URN
     
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  --func_info.authorizer_id
    optional    string    body    后端自定义认证ID
  --func_info.function_urn
    optional    string    body    函数URN
  --func_info.invocation_type
    optional    string    body    调用类型
    - async： 异步
    - sync：同步
  --func_info.network_type
    optional    string    body    对接函数的网络架构类型
    - V1：非VPC网络架构
    - V2：VPC网络架构
  --func_info.remark
    optional    string    body    描述信息。
    > 中文字符必须为UTF-8或者unicode编码。
  --func_info.timeout
    optional    integer    body    服务集成请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000
    
    单位：毫秒。
  --func_info.version
    optional    string    body    函数版本
     
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  --match_mode
    optional    string    body    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  --mock_info.authorizer_id
    optional    string    body    后端自定义认证ID
  --mock_info.header
    optional    string    body    mock后端自定义响应头header
    
    格式：[{"key":"","value": "", "remark:""}, {"key2":"","value2": "","remark2:""}]
    
    参数说明：
    
    key：mock后端自定义响应头header key, 支持英文，数字，中划线，且只能以英文字母或数字开头，1 ~ 64字符
    
    value： mock后端自定义响应头header value，中文字符必须为UTF-8或者unicode编码, 不能为空，最大长度为10240
    
    remark：mock后端自定义响应头header remark，中文字符必须为UTF-8 或者unicode编码，可以为空，最大长度为2048
  --mock_info.remark
    optional    string    body    描述信息。
    > 中文字符必须为UTF-8或者unicode编码。
  --mock_info.result_content
    optional    string    body    返回结果
  --mock_info.status_code
    optional    integer    body    mock后端自定义状态码：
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
    optional    string    body    版本。字符长度不超过64
  --policy_functions.[N]
    optional    array<string>    body    [函数工作流策略后端列表](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[暂不支持](tag:Site)
  --policy_https.[N]
    optional    array<string>    body    web策略后端列表
  --policy_mocks.[N]
    optional    array<string>    body    mock策略后端列表
  --remark
    optional    string    body    API描述。
    
    不允许带有<、>字符
    > 中文字符必须为UTF-8或者unicode编码。
  --req_params.[N].default_value
    optional    string    body    参数默认值
  --req_params.[N].enumerations
    optional    string    body    参数枚举值
  --req_params.[N].json_schema
    optional    string    body    JSON校验规则
    
    暂不支持
  --req_params.[N].location
    optional    string    body    参数位置
  --req_params.[N].max_num
    optional    integer    body    参数最大值
    
    参数类型为NUMBER时有效
  --req_params.[N].max_size
    optional    integer    body    参数最大长度
    
    参数类型为STRING时有效
  --req_params.[N].min_num
    optional    integer    body    参数最小值
    
    参数类型为NUMBER时有效
  --req_params.[N].min_size
    optional    integer    body    参数最小长度
    
    参数类型为STRING时有效
  --req_params.[N].name
    optional    string    body    参数名称。
    由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --req_params.[N].orchestrations.[N]
    optional    array<string>    body    请求参数编排规则列表[，该参数暂不支持](tag:hws,hws_hk,fcs,g42,Site)
    
    请求参数匹配编排规则的生效优先级与列表顺序保持一致，列表中靠前的配置匹配优先级较高
    
    每个API仅允许选择一个参数绑定编排规则，且编排规则不能重复，支持绑定的编排规则数量有配额限制，具体请参见产品介绍的“配额说明”章节
  --req_params.[N].pass_through
    optional    integer    body    是否透传
    - 1：是
    - 2：否
  --req_params.[N].regular
    optional    string    body    正则校验规则
    
    暂不支持
  --req_params.[N].remark
    optional    string    body    描述信息。
    > 中文字符必须为UTF-8或者unicode编码。
  --req_params.[N].required
    optional    integer    body    是否必须
    - 1：是
    - 2：否
    
    location为PATH时，required默认为1，其他场景required默认为2
  --req_params.[N].sample_value
    optional    string    body    参数示例值
  --req_params.[N].type
    optional    string    body    参数类型
  --req_params.[N].valid_enable
    optional    integer    body    是否开启校验
    - 1：开启校验
    - 2：不开启校验
  --response_id
    optional    string    body    分组自定义响应ID
    
    暂不支持
  --result_failure_sample
    optional    string    body    失败返回示例，描述API的异常返回信息。
    > 中文字符必须为UTF-8或者unicode编码。
  --result_normal_sample
    optional    string    body    正常响应示例，描述API的正常返回信息。
    > 中文字符必须为UTF-8或者unicode编码。
  --roma_app_id
    optional    string    body    API归属的集成应用编号
    
    API分组为全局分组时或API绑定自定义域名时必填。
  --tag
    optional    string    body    标签
    
    待废弃，优先使用tags字段
  --tags.[N]
    optional    array<string>    body    标签。
    
    支持英文，数字，中文，特殊符号（-*#%.:_），且只能以中文或英文开头。
    
    默认支持10个标签，如需扩大配额请联系技术工程师修改API_TAG_NUM_LIMIT配置。
  --version
    optional    string    body    API的版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateApiV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateApiV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
        "vpc_channel_port": 0,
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
      "alias_urn": "urn:fss:region01:73d69ae0cfcf460190522d06b60f05ad:function:default:auto_testfunc00000:!a1",
      "authorizer_id": "5b8cd3f06f004115aec69c58f57272c9",
      "function_urn": "'urn:fss:region01:73d69ae0cfcf460190522d06b60f05ad:function:default:auto_testfunc00000'",
      "invocation_type": "async",
      "network_type": "V1",
      "remark": "描述信息",
      "timeout": 3000,
      "version": "latest"
    },
    "group_id": "b9be707660c5406394f8973e087bae20",
    "match_mode": "NORMAL",
    "mock_info": {
      "authorizer_id": "966bc52ccf824b088f2f3d14ac994194",
      "header": "[{\"key\":\"Content-Type\", \"value\":\"application/json\", \"remark\":\"remark1\"}]",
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
        "orchestrations": [
          {}
        ],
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  name
    string    API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头。
    > 中文字符必须为UTF-8或者unicode编码。
  type
    integer    API类型[，该参数暂未使用](tag:hcs,hcs_sm,fcs)
    - 1：公有API
    - 2：私有API
  version
    string    API的版本
  req_protocol
    string    API的请求协议
    - HTTP
    - HTTPS
    - BOTH：同时支持HTTP和HTTPS
  req_method
    string    API的请求方式
  req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ .等特殊字符，总长度不超过512，且满足URI规范。
    
    /apic/health_check为服务集成预置的健康检查路径，当req_method=GET时不支持req_uri=/apic/health_check。
    
    > 需要服从URI规范。
  auth_type
    string    API的认证方式[，site暂不支持IAM认证。](tag:Site)
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  auth_opt.app_code_auth_type
    string    AppCode简易认证类型，仅在auth_type为APP时生效，默认为DISABLE：
    - DISABLE：不开启简易认证
    - HEADER：开启简易认证且AppCode位置在HEADER
  cors
    boolean    是否支持跨域
    - TRUE：支持
    - FALSE：不支持
  match_mode
    string    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  backend_type
    string    后端类型[，site暂不支持函数工作流。](tag:Site)
    - HTTP：web后端
    - FUNCTION：函数工作流
    - MOCK：模拟的后端
    
    仅控制默认后端类型，策略后端不受此字段控制
  remark
    string    API描述。
    
    不允许带有<、>字符
    > 中文字符必须为UTF-8或者unicode编码。
  group_id
    string    API所属的分组编号
  body_remark
    string    API请求体描述，可以是请求体示例、媒体类型、参数等信息。
    > 中文字符必须为UTF-8或者unicode编码。
  result_normal_sample
    string    正常响应示例，描述API的正常返回信息。
    > 中文字符必须为UTF-8或者unicode编码。
  result_failure_sample
    string    失败返回示例，描述API的异常返回信息。
    > 中文字符必须为UTF-8或者unicode编码。
  authorizer_id
    string    前端自定义认证对象的ID
  tags.[N]
    array<string>    标签。
    
    支持英文，数字，中文，特殊符号（-*#%.:_），且只能以中文或英文开头。
    
    默认支持10个标签，如需扩大配额请联系技术工程师修改API_TAG_NUM_LIMIT配置。
  response_id
    string    分组自定义响应ID
    
    暂不支持
  roma_app_id
    string    API归属的集成应用编号
    
    API分组为全局分组时或API绑定自定义域名时必填。
  domain_name
    string    API绑定的自定义域名，使用自定义域名时roma_app_id字段必填。
  tag
    string    标签
    
    待废弃，优先使用tags字段
  content_type
    string    请求内容格式类型：
    
    application/json
    application/xml
    multipart/form-data
    text/plain
  id
    string    API编号
  status
    integer    API状态
      - 1： 有效
      - 2:  锁定
  arrange_necessary
    integer    是否需要编排：1,是;2,否
  register_time
    string    API注册时间
  update_time
    string    API修改时间
  group_name
    string    API所属分组的名称
  group_version
    string    API所属分组的版本
  run_env_name
    string    发布的环境名称
    
    存在多个发布记录时，环境名称之间用|隔开
  run_env_id
    string    发布的环境编号
    
    存在多个发布记录时，环境编号之间用|隔开
  publish_id
    string    发布记录编号
    
    存在多个发布记录时，发布记录编号之间用|隔开
  publish_time
    string    发布时间
    
    存在多个发布记录时，发布时间之间用|隔开
  roma_app_name
    string    API归属的集成应用名称
  ld_api_id
    string    当API的后端为自定义后端时，对应的自定义后端API编号
  backend_api.authorizer_id
    string    后端自定义认证对象的ID
  backend_api.url_domain
    string    后端服务的地址。不使用vpc通道时,url_domain为必填。
    
    
    由主机（IP或域名）和端口号组成，总长度不超过255。格式为主机:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443，HTTP默认端口号为80。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、下划线、中划线组成，且只能以英文开头
  backend_api.req_protocol
    string    请求协议
  backend_api.remark
    string    描述。
    > 中文字符必须为UTF-8或者unicode编码。
  backend_api.req_method
    string    请求方式
  backend_api.version
    string    web后端版本，字符长度不超过16
  backend_api.req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ .等特殊字符，总长度不超过512，且满足URI规范。
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    
    > 需要服从URI规范。
  backend_api.timeout
    integer    服务集成请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000
    
    单位：毫秒。
  backend_api.enable_client_ssl
    boolean    是否开启双向认证
  backend_api.retry_count
    string    服务集成请求后端服务的重试次数，默认为-1，范围[-1,10]
  backend_api.id
    string    编号
  backend_api.status
    integer    后端状态
      - 1： 有效
  backend_api.register_time
    string    注册时间
  backend_api.update_time
    string    修改时间
  backend_api.vpc_channel_info.ecs_id
    string    云服务器ID
  backend_api.vpc_channel_info.ecs_name
    string    云服务器名称
  backend_api.vpc_channel_info.cascade_flag
    boolean    是否使用级联方式
    
    暂不支持
  backend_api.vpc_channel_info.vpc_channel_proxy_host
    string    代理主机
  backend_api.vpc_channel_info.vpc_channel_id
    string    VPC通道编号
  backend_api.vpc_channel_info.vpc_channel_port
    integer    VPC通道端口
  backend_api.vpc_channel_status
    integer    是否使用VPC通道
    - 1：使用VPC通道
    - 2：不使用VPC通道
  api_group_info.id
    string    编号
  api_group_info.name
    string    API分组名称
  api_group_info.status
    integer    状态
      - 1： 有效
      - 2:  锁定
  api_group_info.sl_domain
    string    系统默认分配的子域名
  api_group_info.register_time
    string    创建时间
  api_group_info.update_time
    string    最近修改时间
  api_group_info.on_sell_status
    integer    是否已上架云市场：
    - 1：已上架
    - 2：未上架
    - 3：审核中
    
    [ROMA Connect](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[ROMA Site](tag:Site)暂未对接云市场，此字段默认返回2
  api_group_info.url_domains.[N].id
    string    域名编号
  api_group_info.url_domains.[N].domain
    string    访问域名
  api_group_info.url_domains.[N].cname_status
    integer    域名cname状态：
    - 1：未解析
    - 2：解析中
    - 3：解析成功
    - 4：解析失败
  api_group_info.url_domains.[N].ssl_id
    string    SSL证书编号
  api_group_info.url_domains.[N].ssl_name
    string    SSL证书名称
  api_group_info.url_domains.[N].min_ssl_version
    string    最小ssl协议版本号。支持TLSv1.1或TLSv1.2
  api_group_info.url_domains.[N].verified_client_certificate_enabled
    boolean    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
  api_group_info.url_domains.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。当绑定证书存在trusted_root_ca时为true。
    
    [暂不支持](tag:hcs;fcs;g42;Site)
  api_group_info.url_domains.[N].ssl_infos.[N].ssl_id
    string    SSL证书编号
  api_group_info.url_domains.[N].ssl_infos.[N].ssl_name
    string    SSL证书名称
  api_group_info.url_domains.[N].ssl_infos.[N].algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  api_group_info.url_domains.[N].ssl_infos.[N].type
    string    证书可见范围：
    - instance：当前实例
    - global：全局
  func_info.function_urn
    string    函数URN
  func_info.network_type
    string    对接函数的网络架构类型
    - V1：非VPC网络架构
    - V2：VPC网络架构
  func_info.remark
    string    描述信息。
    > 中文字符必须为UTF-8或者unicode编码。
  func_info.invocation_type
    string    调用类型
    - async： 异步
    - sync：同步
  func_info.version
    string    函数版本
     
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  func_info.alias_urn
    string    函数别名URN
     
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  func_info.timeout
    integer    服务集成请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000
    
    单位：毫秒。
  func_info.authorizer_id
    string    后端自定义认证ID
  func_info.id
    string    编号
  func_info.register_time
    string    注册时间
  func_info.status
    integer    后端状态
      - 1： 有效
  func_info.update_time
    string    修改时间
  mock_info.remark
    string    描述信息。
    > 中文字符必须为UTF-8或者unicode编码。
  mock_info.result_content
    string    返回结果
  mock_info.version
    string    版本。字符长度不超过64
  mock_info.authorizer_id
    string    后端自定义认证ID
  mock_info.status_code
    integer    mock后端自定义状态码：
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
  mock_info.header
    string    mock后端自定义响应头header
    
    格式：[{"key":"","value": "", "remark:""}, {"key2":"","value2": "","remark2:""}]
    
    参数说明：
    
    key：mock后端自定义响应头header key, 支持英文，数字，中划线，且只能以英文字母或数字开头，1 ~ 64字符
    
    value： mock后端自定义响应头header value，中文字符必须为UTF-8或者unicode编码, 不能为空，最大长度为10240
    
    remark：mock后端自定义响应头header remark，中文字符必须为UTF-8 或者unicode编码，可以为空，最大长度为2048
  mock_info.id
    string    编号
  mock_info.register_time
    string    注册时间
  mock_info.status
    integer    后端状态
      - 1： 有效
  mock_info.update_time
    string    修改时间
  req_params.[N]
    array<string>    API的请求参数列表
  backend_params.[N]
    array<string>    API的后端参数列表
  policy_functions.[N]
    array<string>    [函数工作流策略后端列表](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[暂不支持](tag:Site)
  policy_mocks.[N]
    array<string>    mock策略后端列表
  backend_api.authorizer_id
    string    后端自定义认证对象的ID
  backend_api.url_domain
    string    后端服务的地址。不使用vpc通道时,url_domain为必填。
    
    
    由主机（IP或域名）和端口号组成，总长度不超过255。格式为主机:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443，HTTP默认端口号为80。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、下划线、中划线组成，且只能以英文开头
  backend_api.req_protocol
    string    请求协议
  backend_api.remark
    string    描述。
    > 中文字符必须为UTF-8或者unicode编码。
  backend_api.req_method
    string    请求方式
  backend_api.version
    string    web后端版本，字符长度不超过16
  backend_api.req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ .等特殊字符，总长度不超过512，且满足URI规范。
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    
    > 需要服从URI规范。
  backend_api.timeout
    integer    服务集成请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000
    
    单位：毫秒。
  backend_api.enable_client_ssl
    boolean    是否开启双向认证
  backend_api.retry_count
    string    服务集成请求后端服务的重试次数，默认为-1，范围[-1,10]
  backend_api.id
    string    编号
  backend_api.status
    integer    后端状态
      - 1： 有效
  backend_api.register_time
    string    注册时间
  backend_api.update_time
    string    修改时间
  backend_api.vpc_channel_info.ecs_id
    string    云服务器ID
  backend_api.vpc_channel_info.ecs_name
    string    云服务器名称
  backend_api.vpc_channel_info.cascade_flag
    boolean    是否使用级联方式
    
    暂不支持
  backend_api.vpc_channel_info.vpc_channel_proxy_host
    string    代理主机
  backend_api.vpc_channel_info.vpc_channel_id
    string    VPC通道编号
  backend_api.vpc_channel_info.vpc_channel_port
    integer    VPC通道端口
  backend_api.vpc_channel_status
    integer    是否使用VPC通道
    - 1：使用VPC通道
    - 2：不使用VPC通道
  policy_https.[N]
    array<string>    web策略后端列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "api_group_info": {
    "id": "02b157a33b394babb0b08c010bc3d76b",
    "name": "api_group",
    "on_sell_status": 2,
    "register_time": "2022-02-09T02:46:31Z",
    "sl_domain": "02b157a33b394babb0b08c010bc3d76b.apic.****.com",
    "status": 1,
    "update_time": "2022-02-09T02:46:31Z",
    "url_domains": [
      {
        "cname_status": 3,
        "domain": "domain.com",
        "id": "e91b83b07744e8eb1872d695ed4743b",
        "min_ssl_version": "TLSv1.1",
        "ssl_id": "ddsa83b07744e8eb1872d695ed4743b",
        "ssl_name": "certificate"
      }
    ]
  },
  "arrange_necessary": 2,
  "auth_opt": {
    "app_code_auth_type": "DISABLE"
  },
  "auth_type": "APP",
  "authorizer_id": "",
  "backend_api": {
    "authorizer_id": "",
    "enable_client_ssl": false,
    "id": "86686e62cabe44b392ad4a0856165e92",
    "register_time": "2022-02-09T02:46:36.914978278Z",
    "remark": "",
    "req_method": "GET",
    "req_protocol": "HTTP",
    "req_uri": "/test/bechmark",
    "retry_count": "-1",
    "status": 1,
    "timeout": 5000,
    "update_time": "2022-02-09T02:46:36.914978525Z",
    "url_domain": "10.10.10.156:12346",
    "version": "",
    "vpc_channel_info": {
      "cascade_flag": false,
      "vpc_channel_id": "",
      "vpc_channel_port": 0
    },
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
  "body_remark": "",
  "cors": false,
  "domain_name": "",
  "func_info": null,
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "group_name": "api_group_001",
  "group_version": "V2",
  "id": "5f918d104dc84480a75166ba99efff21",
  "ld_api_id": "",
  "match_mode": "NORMAL",
  "mock_info": null,
  "name": "Api_http",
  "policy_functions": null,
  "policy_https": [],
  "policy_mocks": null,
  "publish_id": "",
  "register_time": "2022-02-09T02:46:36.913996908Z",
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
  "req_protocol": "HTTP",
  "req_uri": "/test/http",
  "result_failure_sample": "Failure response example",
  "result_normal_sample": "Normal response example",
  "roma_app_id": "957dcd1e-d8f4-432e-8e71-df55cf772aba",
  "roma_app_name": "app-htyr",
  "run_env_id": "",
  "run_env_name": "",
  "status": 1,
  "tag": "",
  "tags": [
    "webApi"
  ],
  "type": 1,
  "update_time": "2022-02-09T02:46:36.913997175Z",
  "version": "V2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3019",
  "error_msg": "The function URN does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
