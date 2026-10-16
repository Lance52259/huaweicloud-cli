# ListApiVersionDetailV2

查询某个指定的版本详情。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --version_id
    required    string    path    API版本的编号
```

## 请求示例

```bash
hcloud APIG ListApiVersionDetailV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头，3-255个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  type
    integer    API类型
    - 1：公有API
    - 2：私有API
  version
    string    API的版本
  req_protocol
    string    API的请求协议
    - HTTP
    - HTTPS
    - BOTH：同时支持HTTP和HTTPS
    - GRPCS
  req_method
    string    API的请求方式，当API的请求协议为GRPC类型协议时请求方式固定为POST。
  req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512，且满足URI规范。
    
    > 需要服从URI规范。
  auth_type
    string    API的认证方式
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证，当auth_type取值为AUTHORIZER时，authorizer_id字段必须传入
  auth_opt.app_code_auth_type
    string    AppCode简易认证类型，仅在auth_type为APP时生效，默认为DISABLE：
    - DISABLE：不开启简易认证
    - HEADER：开启简易认证且AppCode位置在HEADER
  cors
    boolean    是否支持跨域
    - TRUE：支持
    - FALSE：不支持
  trace_enabled
    boolean    是否开启链路追踪，默认关闭。
  sampling_strategy
    string    采样策略，当选择开启链路追踪时，此字段必填。
    - RATE：按比例采样
  sampling_param
    string    采样参数。
    - 当采样策略为RATE时，此字段取值为字符串化的整数，范围为0-100，缺省为'100'，'100'为采集每个请求，建议与后端应用的采样率保持一致。
  match_mode
    string    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  backend_type
    string    后端类型
    - HTTP：web后端
    - FUNCTION：函数工作流，当backend_type取值为FUNCTION时，func_info字段必须传入
    - MOCK：模拟的后端，当backend_type取值为MOCK时，mock_info字段必须传入
    - GRPC：grpc后端
  remark
    string    API描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  group_id
    string    API所属的分组编号
  body_remark
    string    API请求体描述，可以是请求体示例、媒体类型、参数等信息。字符长度不超过20480
    > 中文字符必须为UTF-8或者unicode编码。
  result_normal_sample
    string    正常响应示例，描述API的正常返回信息。字符长度不超过20480
    > 中文字符必须为UTF-8或者unicode编码。
    
    当API的请求协议为GRPC类型时不支持配置。
  result_failure_sample
    string    失败返回示例，描述API的异常返回信息。字符长度不超过20480
    > 中文字符必须为UTF-8或者unicode编码。
    
    当API的请求协议为GRPC类型时不支持配置。
  authorizer_id
    string    前端自定义认证对象的ID
  tags.[N]
    array<string>    标签。
    
    支持英文，数字，中文，特殊符号（-*#%.:_），且只能以中文或英文开头。
    
    默认支持10个标签，如需扩大配额请联系技术工程师修改API_TAG_NUM_LIMIT配置。
  response_id
    string    分组自定义响应ID
  roma_app_id
    string    集成应用ID
    
    暂不支持
  domain_name
    string    API绑定的自定义域名
    
    暂不支持
  tag
    string    标签
    
    待废弃，优先使用tags字段
  content_type
    string    请求内容格式类型：
    
    application/json
    application/xml
    multipart/form-data
    text/plain
  is_send_fg_body_base64
    boolean    是否对与FunctionGraph交互场景的body进行Base64编码。仅当content_type为application/json时，可以不对body进行Base64编码。
    应用场景：
    - 自定义认证
    - 绑定断路器插件，且断路器后端降级策略为函数后端
    - API后端类型为函数工作流
  id
    string    API编号
  status
    integer    API状态
      - 1： 有效
  arrange_necessary
    integer    是否需要编排
  register_time
    string    API注册时间
  update_time
    string    API修改时间
  group_name
    string    API所属分组的名称
  group_version
    string    API所属分组的版本
    
    默认V1，其他版本暂不支持
  run_env_id
    string    发布的环境编号
    
    存在多个发布记录时，环境编号之间用|隔开
  run_env_name
    string    发布的环境名称
    
    存在多个发布记录时，环境名称之间用|隔开
  publish_id
    string    发布记录编号
    
    存在多个发布记录时，发布记录编号之间用|隔开
  publish_time
    string    发布时间
    
    存在多个发布记录时，发布时间之间用|隔开
  roma_app_name
    string    API归属的集成应用名称
    
    暂不支持
  ld_api_id
    string    当API的后端为自定义后端时，对应的自定义后端API编号
    
    暂不支持
  backend_api.authorizer_id
    string    后端自定义认证对象的ID
  backend_api.url_domain
    string    后端服务的地址。后端服务不使用VPC通道时，参数必选
    
    
    由主机（IP或域名）和端口号组成，总长度不超过255。格式为主机:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443，HTTP默认端口号为80。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、下划线、中划线组成，且只能以英文开头
  backend_api.req_protocol
    string    请求协议，后端类型为GRPC&GRPCS时请求协议可选GRPC、GRPCS，当vpc_channel_status取值为1或者2时，该字段必填。
  backend_api.remark
    string    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  backend_api.req_method
    string    请求方式，后端类型为GRPC&GRPCS时请求方式固定为POST，当vpc_channel_status取值为1或者2时，该字段必填。
  backend_api.version
    string    web后端版本，字符长度不超过16
  backend_api.req_uri
    string    请求地址，当vpc_channel_status取值为1或者2时，该字段必填。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512字符，且满足URI规范。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3~32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    
    > 需要服从URI规范。
    
    后端类型为GRPC时请求地址固定为/
  backend_api.timeout
    integer    API网关请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000。
    
    单位：毫秒。
  backend_api.enable_client_ssl
    boolean    是否开启双向认证
  backend_api.retry_count
    string    请求后端服务的重试次数，默认为-1，范围[-1,10]。
    
    当该值为-1时，幂等的接口会重试1次，非幂等的不会重试。POST，PATCH方法为非幂等；GET，HEAD，PUT，OPTIONS和DELETE等方法为幂等的。
  backend_api.enable_sm_channel
    boolean    是否启用SM商密通道。
    
    仅实例支持SM系列商密算法的实例时支持开启。
  backend_api.member_group_url_infos.[N].member_group_id
    string    后端服务器分组ID。
  backend_api.member_group_url_infos.[N].req_protocol
    string    请求协议。
  backend_api.member_group_url_infos.[N].req_method
    string    请求方式。
  backend_api.member_group_url_infos.[N].req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512字符，且满足URI规范。
    支持环境变量，使用环境变量时，每个变量名的长度为3~32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    > 需要服从URI规范。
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
  api_group_info.sl_domain
    string    系统默认分配的子域名
  api_group_info.register_time
    string    创建时间
  api_group_info.update_time
    string    最近修改时间
  api_group_info.on_sell_status
    integer    是否已上架云商店：
    - 1：已上架
    - 2：未上架
    - 3：审核中
    
    [暂不支持](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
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
    string    SSL证书编号。当绑定的证书有RSA类型时，该字段有值，且展示对应RSA证书的编号。
  api_group_info.url_domains.[N].ssl_name
    string    SSL证书名称。当绑定的证书有RSA类型时，该字段有值，且展示对应RSA证书的名称。
  api_group_info.url_domains.[N].min_ssl_version
    string    最小ssl协议版本号。支持TLSv1.1或TLSv1.2
  api_group_info.url_domains.[N].verified_client_certificate_enabled
    boolean    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
  api_group_info.url_domains.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。只有当域名绑定的所有证书都存在信任的根证书CA时为true。
  api_group_info.url_domains.[N].ingress_http_port
    integer    访问该域名绑定的http协议入方向端口，-1表示无端口且协议不支持，可使用80默认端口，其他有效端口允许的取值范围为1024~49151，需为实例已开放的HTTP协议的自定义入方向端口。
    
    当创建域名时，该参数未填表示用默认80端口；如果填写该参数，则必须同时填写https_port；如果要http_port和https_port同时使用默认端口，则两个参数都不填。
    
    当修改域名时，该参数未填表示不修改该端口。
  api_group_info.url_domains.[N].ingress_https_port
    integer    访问该域名绑定的https协议入方向端口，-1表示无端口且协议不支持，可使用443默认端口，其他有效端口允许的取值范围为1024~49151，需为实例已开放的HTTPS协议的自定义入方向端口。
    
    当创建域名时，该参数未填表示用默认443端口；如果填写该参数，则必须同时填写http_port；如果要http_port和https_port同时使用默认端口，则两个参数都不填。
    
    当修改域名时，该参数未填表示不修改该端口。
  api_group_info.url_domains.[N].ssl_infos.[N].ssl_id
    string    SSL证书编号。
  api_group_info.url_domains.[N].ssl_infos.[N].ssl_name
    string    SSL证书名称。
  api_group_info.url_domains.[N].ssl_infos.[N].algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
  api_group_info.url_domains.[N].ssl_infos.[N].type
    integer    证书可见范围：
    - 1: 当前实例
    - 2: 全局
  api_group_info.url_domains.[N].ssl_infos.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。当绑定证书存在trusted_root_ca时为true。
  api_group_info.sl_domain_access_enabled
    boolean    调试域名是否可以访问，true表示可以访问，false表示禁止访问
  func_info.function_urn
    string    函数URN
  func_info.remark
    string    描述信息。长度不超过255个字符
    > 中文字符必须为UTF-8或者unicode编码。
  func_info.invocation_type
    string    调用类型
    - async： 异步
    - sync：同步
  func_info.network_type
    string    对接函数的网络架构类型
    - V1：非VPC网络架构
    - V2：VPC网络架构
  func_info.version
    string    函数版本
     
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  func_info.alias_urn
    string    函数别名URN
     
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  func_info.timeout
    integer    API网关请求后端服务的超时时间。函数网络架构为V1时最大超时时间为60000，V2最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000。
    
    单位：毫秒。
  func_info.authorizer_id
    string    后端自定义认证ID
  func_info.req_protocol
    string    函数后端的请求协议：HTTPS、GRPCS，默认值为HTTPS，前端配置中的请求协议为GRPCS时可选GRPCS。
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
    string    描述信息。长度不超过255个字符
    > 中文字符必须为UTF-8或者unicode编码。
  mock_info.result_content
    string    返回结果
  mock_info.version
    string    版本。字符长度不超过64
  mock_info.authorizer_id
    string    后端自定义认证ID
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
    array<string>    函数工作流策略后端列表
  policy_mocks.[N]
    array<string>    mock策略后端列表
  backend_api.authorizer_id
    string    后端自定义认证对象的ID
  backend_api.url_domain
    string    后端服务的地址。后端服务不使用VPC通道时，参数必选
    
    
    由主机（IP或域名）和端口号组成，总长度不超过255。格式为主机:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443，HTTP默认端口号为80。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、下划线、中划线组成，且只能以英文开头
  backend_api.req_protocol
    string    请求协议，后端类型为GRPC&GRPCS时请求协议可选GRPC、GRPCS，当vpc_channel_status取值为1或者2时，该字段必填。
  backend_api.remark
    string    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  backend_api.req_method
    string    请求方式，后端类型为GRPC&GRPCS时请求方式固定为POST，当vpc_channel_status取值为1或者2时，该字段必填。
  backend_api.version
    string    web后端版本，字符长度不超过16
  backend_api.req_uri
    string    请求地址，当vpc_channel_status取值为1或者2时，该字段必填。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512字符，且满足URI规范。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3~32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    
    > 需要服从URI规范。
    
    后端类型为GRPC时请求地址固定为/
  backend_api.timeout
    integer    API网关请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000。
    
    单位：毫秒。
  backend_api.enable_client_ssl
    boolean    是否开启双向认证
  backend_api.retry_count
    string    请求后端服务的重试次数，默认为-1，范围[-1,10]。
    
    当该值为-1时，幂等的接口会重试1次，非幂等的不会重试。POST，PATCH方法为非幂等；GET，HEAD，PUT，OPTIONS和DELETE等方法为幂等的。
  backend_api.enable_sm_channel
    boolean    是否启用SM商密通道。
    
    仅实例支持SM系列商密算法的实例时支持开启。
  backend_api.member_group_url_infos.[N].member_group_id
    string    后端服务器分组ID。
  backend_api.member_group_url_infos.[N].req_protocol
    string    请求协议。
  backend_api.member_group_url_infos.[N].req_method
    string    请求方式。
  backend_api.member_group_url_infos.[N].req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512字符，且满足URI规范。
    支持环境变量，使用环境变量时，每个变量名的长度为3~32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    > 需要服从URI规范。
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
