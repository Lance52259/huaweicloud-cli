# ListApiRuntimeDefinitionV2

查询指定的API在指定的环境上的运行时定义，默认查询RELEASE环境上的运行时定义。

API的定义分为临时定义和运行时定义，分别代表如下含义：
- 临时定义：API在编辑中的定义，表示用户最后一次编辑后的API的状态
- 运行时定义：API在发布到某个环境时，对发布时的API的临时定义进行快照，固化出来的API的状态。

访问某个环境上的API，其实访问的就是其运行时的定义

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/runtime/{{api_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --env_id
    optional    string    query    API的发布环境编号
```

## 请求示例

```bash
hcloud APIG ListApiRuntimeDefinitionV2/v2 --cli-profile=profileName --project_id=value --api_id=value --instance_id=value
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
  group_name
    string    API所属分组的名称
  run_env_name
    string    发布的环境名
  run_env_id
    string    发布的环境id
  publish_id
    string    发布记录的编号
  sl_domain
    string    分组的二级域名
  sl_domains.[N]
    array<string>    系统默认分配的子域名列表
  req_params.[N]
    array<string>    API的请求参数列表
```

## 输出示例

### 成功响应示例（HTTP 200）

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
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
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
