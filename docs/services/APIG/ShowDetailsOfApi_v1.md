# ShowDetailsOfApi

查看指定的API的详细信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/apis/{{api_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_id
    required    string    path    API的编号
```

## 请求示例

```bash
hcloud APIG ShowDetailsOfApi/v1 --cli-profile=profileName --api_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  arrange_necessary
    integer    是否需要编排
  backend_type
    string    后端类型
  response_id
    string    分组自定义响应ID
  backend_api.vpc_info
    string    VPC通道信息
  backend_api.req_protocol
    string    请求协议
  backend_api.remark
    string    描述
  backend_api.req_method
    string    请求方式
  backend_api.version
    string    版本
  backend_api.register_time
    string    注册时间
  backend_api.req_uri
    string    请求地址
  backend_api.timeout
    integer    访问超时时间，单位：毫秒
  backend_api.update_time
    string    修改时间
  backend_api.vpc_status
    integer    是否使用VPC通道
  backend_api.url_domain
    string    后端endpoint
  backend_api.id
    string    编号
  backend_api.status
    integer    状态
  cors
    boolean    是否支持跨域
  remark
    string    API描述
  type
    integer    API类型
  register_time
    string    API注册时间
  req_uri
    string    API的访问地址
  mock_info.update_time
    string    修改时间
  mock_info.remark
    string    描述信息。长度不超过255个字符
  mock_info.result_content
    string    返回结果
  mock_info.id
    string    编号
  mock_info.version
    string    版本。字符长度不超过64
  mock_info.register_time
    string    注册时间
  mock_info.status
    integer    状态
  update_time
    string    API修改时间
  backend_params.[N].req_param_id
    string    对应的请求参数编号
  backend_params.[N].origin
    string    参数类别
  backend_params.[N].name
    string    参数名称
  backend_params.[N].remark
    string    描述
  backend_params.[N].location
    string    参数位置
  backend_params.[N].id
    string    参数编号
  backend_params.[N].value
    string    参数值
  id
    string    API编号
  tags
    string    标签
  policy_functions.[N].effect_mode
    string    关联的策略组合模式ALL、ANY
  policy_functions.[N].function_urn
    string    函数URN
  policy_functions.[N].name
    string    策略后端名称
  policy_functions.[N].backend_params.[N].req_param_id
    string    对应的请求参数编号
  policy_functions.[N].backend_params.[N].origin
    string    参数类别
  policy_functions.[N].backend_params.[N].name
    string    参数名称
  policy_functions.[N].backend_params.[N].remark
    string    描述
  policy_functions.[N].backend_params.[N].location
    string    参数位置
  policy_functions.[N].backend_params.[N].id
    string    参数编号
  policy_functions.[N].backend_params.[N].value
    string    参数值
  policy_functions.[N].invocation_type
    string    调用类型:async|sync
  policy_functions.[N].id
    string    编号
  policy_functions.[N].conditions.[N].req_param_name
    string    关联的请求参数对象名称
  policy_functions.[N].conditions.[N].req_param_id
    string    关联的请求参数对象编号
  policy_functions.[N].conditions.[N].condition_type
    string    策略条件
  policy_functions.[N].conditions.[N].condition_origin
    string    策略类型
  policy_functions.[N].conditions.[N].condition_value
    string    策略值
  policy_functions.[N].conditions.[N].id
    string    编号
  policy_functions.[N].conditions.[N].req_param_location
    string    关联的请求参数对象位置
  policy_functions.[N].version
    string    版本
  policy_functions.[N].timeout
    integer    超时时间，单位：毫秒
  auth_type
    string    API的认证方式
  auth_opt
    string    API认证方式参数
  group_name
    string    API所属分组的名称
  req_protocol
    string    API的请求协议
  req_method
    string    API的请求方式
  result_normal_sample
    string    正常响应示例，描述API的正常返回信息
  version
    string    API的版本
  result_failure_sample
    string    失败返回示例，描述API的异常返回信息
  req_params.[N].default_value
    string    参数默认值
  req_params.[N].enumerations
    string    参数枚举值
  req_params.[N].remark
    string    描述
  req_params.[N].type
    string    参数类型
  req_params.[N].max_size
    integer    参数最大长度
  req_params.[N].required
    integer    是否必须
  req_params.[N].sample_value
    string    参数示例值
  req_params.[N].json_schema
    string    JSON校验规则（暂不支持）
  req_params.[N].min_num
    integer    参数最小值（参数类型为NUMBER时有效）
  req_params.[N].valid_enable
    integer    是否开启校验
  req_params.[N].name
    string    参数名称
  req_params.[N].location
    string    参数位置
  req_params.[N].min_size
    integer    参数最小长度
  req_params.[N].id
    string    参数编号
  req_params.[N].max_num
    integer    参数最大值（参数类型为NUMBER时有效）
  req_params.[N].regular
    string    正则校验规则（暂不支持）
  body_remark
    string    API请求体描述，可以是请求体示例、媒体类型、参数等信息
  group_id
    string    API所属的分组编号
  match_mode
    string    API的匹配方式
  name
    string    API名称
  policy_mocks.[N].effect_mode
    string    关联的策略组合模式
  policy_mocks.[N].name
    string    策略后端名称
  policy_mocks.[N].backend_params.[N].req_param_id
    string    对应的请求参数编号
  policy_mocks.[N].backend_params.[N].origin
    string    参数类别
  policy_mocks.[N].backend_params.[N].name
    string    参数名称
  policy_mocks.[N].backend_params.[N].remark
    string    描述
  policy_mocks.[N].backend_params.[N].location
    string    参数位置
  policy_mocks.[N].backend_params.[N].id
    string    参数编号
  policy_mocks.[N].backend_params.[N].value
    string    参数值
  policy_mocks.[N].result_content
    string    返回结果
  policy_mocks.[N].id
    string    编号
  policy_mocks.[N].conditions.[N].req_param_name
    string    关联的请求参数对象名称
  policy_mocks.[N].conditions.[N].req_param_id
    string    关联的请求参数对象编号
  policy_mocks.[N].conditions.[N].condition_type
    string    策略条件
  policy_mocks.[N].conditions.[N].condition_origin
    string    策略类型
  policy_mocks.[N].conditions.[N].condition_value
    string    策略值
  policy_mocks.[N].conditions.[N].id
    string    编号
  policy_mocks.[N].conditions.[N].req_param_location
    string    关联的请求参数对象位置
  func_info.update_time
    string    修改时间
  func_info.function_urn
    string    函数URN
  func_info.remark
    string    描述
  func_info.invocation_type
    string    调用类型:async|sync
  func_info.id
    string    编号
  func_info.version
    string    版本
  func_info.register_time
    string    注册时间
  func_info.timeout
    integer    超时时间，单位：毫秒
  func_info.status
    integer    状态
  policy_https.[N].effect_mode
    string    关联的策略组合模式
  policy_https.[N].vpc_info
    string    VPC通道信息
  policy_https.[N].vpc_status
    integer    是否使用VPC通道
  policy_https.[N].name
    string    策略后端名称
  policy_https.[N].url_domain
    string    后端服务的地址
  policy_https.[N].req_protocol
    string    请求协议
  policy_https.[N].backend_params.[N].req_param_id
    string    对应的请求参数编号
  policy_https.[N].backend_params.[N].origin
    string    参数类别
  policy_https.[N].backend_params.[N].name
    string    参数名称
  policy_https.[N].backend_params.[N].remark
    string    描述
  policy_https.[N].backend_params.[N].location
    string    参数位置
  policy_https.[N].backend_params.[N].id
    string    参数编号
  policy_https.[N].backend_params.[N].value
    string    参数值
  policy_https.[N].id
    string    参数编号
  policy_https.[N].req_method
    string    请求方式
  policy_https.[N].conditions.[N].req_param_name
    string    关联的请求参数对象名称
  policy_https.[N].conditions.[N].req_param_id
    string    关联的请求参数对象编号
  policy_https.[N].conditions.[N].condition_type
    string    策略条件
  policy_https.[N].conditions.[N].condition_origin
    string    策略类型
  policy_https.[N].conditions.[N].condition_value
    string    策略值
  policy_https.[N].conditions.[N].id
    string    编号
  policy_https.[N].conditions.[N].req_param_location
    string    关联的请求参数对象位置
  policy_https.[N].req_uri
    string    请求地址
  policy_https.[N].timeout
    integer    访问超时时间，单位：毫秒
  status
    integer    API的状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arrange_necessary": 2,
  "auth_type": "APP",
  "backend_api": {
    "id": "3442ffd031814e3a8f133a9f1ea08453",
    "register_time": "2018-08-15T03:41:11.1019236Z",
    "req_method": "GET",
    "req_protocol": "HTTP",
    "req_uri": "/test",
    "status": 1,
    "timeout": 1000,
    "update_time": "2018-08-15T03:41:11.1019236Z",
    "url_domain": "xxxxxxxxxxx",
    "vpc_status": 2
  },
  "backend_params": [
    {
      "id": "44e03de2351e43a8b18ba9ec1e71d2e9",
      "location": "QUERY",
      "name": "tenant_id",
      "origin": "REQUEST",
      "req_param_id": "593c5560e0924e00af08fb458f850ecb",
      "value": "tenant_id"
    },
    {
      "id": "b60fbcb5b86f4f5c8705c445b9bd6325",
      "location": "QUERY",
      "name": "city",
      "origin": "REQUEST",
      "req_param_id": "e0b91bc81ae54f8ea850848d782d6e1e",
      "value": "city"
    }
  ],
  "backend_type": "HTTP",
  "cors": false,
  "group_id": "f71f69876f90456ca6fd18ed012fdc11",
  "group_name": "group0002",
  "id": "81efcfd94b8747a0b21e8c04144a4e8c",
  "match_mode": "NORMAL",
  "name": "test",
  "policy_https": [
    {
      "backend_params": [
        {
          "id": "44e03de2351e43a8b18ba9ec1e71d2e8",
          "location": "QUERY",
          "name": "project_id",
          "origin": "REQUEST",
          "req_param_id": "593c5560e0924e00af08fb458f850ecb",
          "value": "bbbb"
        }
      ],
      "conditions": [
        {
          "condition_origin": "param",
          "condition_type": "pattern",
          "condition_value": "^[0-9]$",
          "id": "44e03de2351e43a8b18ba9ec1e71d2e9",
          "req_param_id": "b60fbcb5b86f4f5c8705c445b9sda325",
          "req_param_location": "PATH",
          "req_param_name": "project_id"
        }
      ],
      "effect_mode": "ANY",
      "id": "44e03de2351e43a8b18ba9ec1e71d2e8",
      "name": "policy001",
      "req_method": "GET",
      "req_protocol": "http",
      "req_uri": "/test/policy",
      "timeout": 10000,
      "url_domain": "xxxxxxxxxxx",
      "vpc_status": 2
    }
  ],
  "register_time": "2018-08-15T03:41:11.0239936Z",
  "req_method": "GET",
  "req_params": [
    {
      "id": "593c5560e0924e00af08fb458f850ecb",
      "location": "PATH",
      "name": "tenant_id",
      "required": 1,
      "type": "STRING",
      "valid_enable": 2
    },
    {
      "id": "e0b91bc81ae54f8ea850848d782d6e1e",
      "location": "QUERY",
      "name": "city",
      "required": 2,
      "type": "STRING",
      "valid_enable": 2
    }
  ],
  "req_protocol": "HTTPS",
  "req_uri": "/test/{tenant_id}",
  "result_normal_sample": "hello world!",
  "status": 1,
  "tag": "test",
  "type": 1,
  "update_time": "2018-08-15T03:41:11.0239936Z",
  "version": "V0.0.1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
