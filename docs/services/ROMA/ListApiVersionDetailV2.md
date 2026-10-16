# ListApiVersionDetailV2

查询某个指定的版本详情。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --version_id
    required    string    path    API版本的编号
```

## 请求示例

```bash
hcloud ROMA ListApiVersionDetailV2 --cli-profile=profileName --project_id=value --instance_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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
  sl_domain
    string    系统默认分配的子域名
  sl_domains.[N]
    array<string>    系统默认分配的子域名列表
  version_id
    string    版本编号
  publish_time
    string    版本发布时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_group_info": null,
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
  "body_remark": "",
  "cors": false,
  "domain_name": "",
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "group_name": "api_group_001",
  "group_version": "",
  "id": "5f918d104dc84480a75166ba99efff21",
  "ld_api_id": "",
  "match_mode": "NORMAL",
  "name": "Api_http",
  "publish_id": "",
  "publish_time": "2020-08-03T01:36:00Z",
  "register_time": "2020-07-31T12:42:51Z",
  "remark": "Web backend Api",
  "req_method": "GET",
  "req_protocol": "HTTPS",
  "req_uri": "/test/http",
  "result_failure_sample": "Failure response example",
  "result_normal_sample": "Normal response example",
  "roma_app_id": "f77f5e81d9cb4424bf704ef2b0ac7600",
  "roma_app_name": "roma-test",
  "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "run_env_name": "RELEASE",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "tag": "",
  "tags": [],
  "type": 1,
  "update_time": "2020-08-02T16:32:47.046289Z",
  "version": "V0.0.1",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
  "error_code": "APIG.3022",
  "error_msg": "The API version does not exist,id:ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
