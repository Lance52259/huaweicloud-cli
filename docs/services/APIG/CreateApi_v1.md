# CreateApi

添加一个API，API即一个服务接口，具体的服务能力。API分为两部分，第一部分为面向API使用者的API接口，定义了使用者如何调用这个API。第二部分面向API提供者，由API提供者定义这个API的真实的后端情况，定义了API网关如何去访问真实的后端服务。API的真实后端服务目前支持三种类型：传统的HTTP/HTTPS形式的web后端、函数工作流、MOCK。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/apis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --auth_type
    required    string    body    API的认证方式
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  --backend_type
    required    string    body    后端类型
    - HTTP：web后端
    - FUNCTION：函数工作流
    - MOCK：模拟的后端
  --group_id
    required    string    body    API所属的分组编号
  --name
    required    string    body    API名称长度。
    为3 ~ 64位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以英文或中文开头。
    > 中文字符必须为UTF-8或者unicode编码。
  --req_method
    required    string    body    API的请求方式：GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY
  --req_protocol
    required    string    body    API的请求协议
    - HTTP
    - HTTPS
    - BOTH：同时支持HTTP和HTTPS
    默认：HTTPS
  --req_uri
    required    string    body    API的访问地址
    > 需要服从URI规范。
  --type
    required    integer    body    API类型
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
  --backend_api.remark
    optional    string    body    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  --backend_api.req_method
    optional    string    body    请求方式：GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY
  --backend_api.req_protocol
    optional    string    body    请求协议：HTTP、HTTPS
  --backend_api.req_uri
    optional    string    body    请求地址。总长度不超过512，且满足URI规范。支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    > 需要服从URI规范。
  --backend_api.timeout
    optional    integer    body    API网关请求后端服务的超时时间，最大60000，最小为1。单位：毫秒。默认值：45000，请求参数值不在合法范围内时将使用默认值
  --backend_api.url_domain
    optional    string    body    后端服务的地址。
    
    由域名（或IP地址）和端口号组成，总长度不超过255。格式为域名:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443，HTTP默认端口号为80。
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、下划线、中划线组成，且只能以英文开头。
  --backend_api.version
    optional    string    body    web后端版本，字符长度不超过16
  --backend_api.vpc_info.vpc_id
    optional    string    body    VPC通道编号
  --backend_api.vpc_info.vpc_proxy_host
    optional    string    body    代理主机
  --backend_api.vpc_status
    optional    integer    body    是否使用VPC通道
    - 1 : 使用VPC通道
    - 2 : 不使用VPC通道
  --backend_params.[N].location
    optional    string    body    参数位置：PATH、QUERY、HEADER
  --backend_params.[N].name
    optional    string    body    参数名称。
    长度为1 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --backend_params.[N].origin
    optional    string    body    参数类别：REQUEST、CONSTANT、SYSTEM
  --backend_params.[N].remark
    optional    string    body    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  --backend_params.[N].value
    optional    string    body    参数值。字符长度不超过255，类别为REQUEST时，值为req_params中的参数名称；类别为CONSTANT时，值为参数真正的值；类别为SYSTEM时，值为网关参数名称
  --body_remark
    optional    string    body    API请求体描述，可以是请求体示例、媒体类型、参数等信息。字符长度不超过20480
    > 中文字符必须为UTF-8或者unicode编码。
  --cors
    optional    boolean    body    是否支持跨域
    - TRUE：支持
    - FALSE：不支持
    默认：FALSE
  --func_info.function_urn
    optional    string    body    函数URN
  --func_info.invocation_type
    optional    string    body    调用类型:async|sync （异步|同步）
  --func_info.remark
    optional    string    body    描述信息。长度不超过255个字符
    > 中文字符必须为UTF-8或者unicode编码。
  --func_info.timeout
    optional    integer    body    API网关请求函数服务的超时时间，最大60000，最小为1。单位：毫秒。默认值：45000，请求参数值不在合法范围内时将使用默认值
  --func_info.version
    optional    string    body    版本。字符长度不超过64
  --match_mode
    optional    string    body    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  --mock_info.remark
    optional    string    body    描述信息。长度不超过255个字符
    > 中文字符必须为UTF-8或者unicode编码。
  --mock_info.result_content
    optional    string    body    返回结果
  --mock_info.version
    optional    string    body    版本。字符长度不超过64
  --policy_functions.[N].backend_params.[N].location
    optional    string    body    参数位置：PATH、QUERY、HEADER
  --policy_functions.[N].backend_params.[N].name
    optional    string    body    参数名称。
    长度为1 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --policy_functions.[N].backend_params.[N].origin
    optional    string    body    参数类别：REQUEST、CONSTANT、SYSTEM
  --policy_functions.[N].backend_params.[N].remark
    optional    string    body    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  --policy_functions.[N].backend_params.[N].value
    optional    string    body    参数值。字符长度不超过255，类别为REQUEST时，值为req_params中的参数名称；类别为CONSTANT时，值为参数真正的值；类别为SYSTEM时，值为网关参数名称
  --policy_functions.[N].conditions.[N].condition_origin
    optional    string    body    策略类型
    - param：参数
    - source：源IP
  --policy_functions.[N].conditions.[N].condition_type
    optional    string    body    策略条件
    - exact：绝对匹配
    - enum：枚举
    - pattern：正则
    策略类型为param时必选
  --policy_functions.[N].conditions.[N].condition_value
    optional    string    body    策略值
  --policy_functions.[N].conditions.[N].req_param_name
    optional    string    body    关联的请求参数对象名称。策略类型为param时必选
  --policy_functions.[N].effect_mode
    optional    string    body    关联的策略组合模式ALL、ANY
  --policy_functions.[N].function_urn
    optional    string    body    函数URN
  --policy_functions.[N].invocation_type
    optional    string    body    调用类型:async|sync （异步|同步）
  --policy_functions.[N].name
    optional    string    body    策略后端名称。长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以中文或英文开头。
  --policy_functions.[N].timeout
    optional    integer    body    API网关请求函数服务的超时时间，最大60000，最小为1。单位：毫秒。默认值：45000，请求参数值不在合法范围内时将使用默认值
  --policy_functions.[N].version
    optional    string    body    版本。字符长度不超过64
  --policy_https.[N].backend_params.[N].location
    optional    string    body    参数位置：PATH、QUERY、HEADER
  --policy_https.[N].backend_params.[N].name
    optional    string    body    参数名称。
    长度为1 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --policy_https.[N].backend_params.[N].origin
    optional    string    body    参数类别：REQUEST、CONSTANT、SYSTEM
  --policy_https.[N].backend_params.[N].remark
    optional    string    body    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  --policy_https.[N].backend_params.[N].value
    optional    string    body    参数值。字符长度不超过255，类别为REQUEST时，值为req_params中的参数名称；类别为CONSTANT时，值为参数真正的值；类别为SYSTEM时，值为网关参数名称
  --policy_https.[N].conditions.[N].condition_origin
    optional    string    body    策略类型
    - param：参数
    - source：源IP
  --policy_https.[N].conditions.[N].condition_type
    optional    string    body    策略条件
    - exact：绝对匹配
    - enum：枚举
    - pattern：正则
    策略类型为param时必选
  --policy_https.[N].conditions.[N].condition_value
    optional    string    body    策略值
  --policy_https.[N].conditions.[N].req_param_name
    optional    string    body    关联的请求参数对象名称。策略类型为param时必选
  --policy_https.[N].effect_mode
    optional    string    body    关联的策略组合模式ALL、ANY
  --policy_https.[N].name
    optional    string    body    策略后端名称。
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以中文或英文开头。
  --policy_https.[N].req_method
    optional    string    body    请求方式：GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY
  --policy_https.[N].req_protocol
    optional    string    body    请求协议：HTTP、HTTPS
  --policy_https.[N].req_uri
    optional    string    body    请求地址。总长度不超过512，且满足URI规范。支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    > 需要服从URI规范。
  --policy_https.[N].timeout
    optional    integer    body    API网关请求后端服务的超时时间，最大60000，最小为1。单位：毫秒。默认值：45000，请求参数值不在合法范围内时将使用默认值
  --policy_https.[N].url_domain
    optional    string    body    策略后端的Endpoint。
    由域名（或IP地址）和端口号组成，总长度不超过255。格式为域名:端口（如：apig.example.com:7443）。如果不写端口，则HTTPS默认端口号为443， HTTP默认端口号为80。
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、“_”、“-”组成，且只能以英文开头。
  --policy_https.[N].vpc_info.vpc_id
    optional    string    body    VPC通道编号
  --policy_https.[N].vpc_info.vpc_proxy_host
    optional    string    body    代理主机
  --policy_https.[N].vpc_status
    optional    integer    body    是否使用VPC通道
    - 1 : 使用VPC通道
    - 2 : 不使用VPC通道
  --policy_mocks.[N].backend_params.[N].location
    optional    string    body    参数位置：PATH、QUERY、HEADER
  --policy_mocks.[N].backend_params.[N].name
    optional    string    body    参数名称。
    长度为1 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --policy_mocks.[N].backend_params.[N].origin
    optional    string    body    参数类别：REQUEST、CONSTANT、SYSTEM
  --policy_mocks.[N].backend_params.[N].remark
    optional    string    body    描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  --policy_mocks.[N].backend_params.[N].value
    optional    string    body    参数值。字符长度不超过255，类别为REQUEST时，值为req_params中的参数名称；类别为CONSTANT时，值为参数真正的值；类别为SYSTEM时，值为网关参数名称
  --policy_mocks.[N].conditions.[N].condition_origin
    optional    string    body    策略类型
    - param：参数
    - source：源IP
  --policy_mocks.[N].conditions.[N].condition_type
    optional    string    body    策略条件
    - exact：绝对匹配
    - enum：枚举
    - pattern：正则
    策略类型为param时必选
  --policy_mocks.[N].conditions.[N].condition_value
    optional    string    body    策略值
  --policy_mocks.[N].conditions.[N].req_param_name
    optional    string    body    关联的请求参数对象名称。策略类型为param时必选
  --policy_mocks.[N].effect_mode
    optional    string    body    关联的策略组合模式ALL、ANY
  --policy_mocks.[N].name
    optional    string    body    策略后端名称。长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以中文或英文开头。
  --policy_mocks.[N].result_content
    optional    string    body    返回结果
  --remark
    optional    string    body    API描述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
  --req_params.[N].default_value
    optional    string    body    参数默认值
  --req_params.[N].enumerations
    optional    string    body    参数枚举值
  --req_params.[N].json_schema
    optional    string    body    JSON校验规则（暂不支持）
  --req_params.[N].location
    optional    string    body    参数位置：PATH、QUERY、HEADER
  --req_params.[N].max_num
    optional    integer    body    参数最大值（参数类型为NUMBER时有效）
  --req_params.[N].max_size
    optional    integer    body    参数最大长度
  --req_params.[N].min_num
    optional    integer    body    参数最小值（参数类型为NUMBER时有效）
  --req_params.[N].min_size
    optional    integer    body    参数最小长度
  --req_params.[N].name
    optional    string    body    参数名称。
    长度为1 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线、英文句号组成，且只能以英文开头。
  --req_params.[N].regular
    optional    string    body    正则校验规则（暂不支持）
  --req_params.[N].remark
    optional    string    body    描述信息。长度不超过255个字符
    > 中文字符必须为UTF-8或者unicode编码。
  --req_params.[N].required
    optional    integer    body    是否必须
    - 1：是
    - 2：否
    location为PATH时，required默认为1，其他场景required默认为2
  --req_params.[N].sample_value
    optional    string    body    参数示例值
  --req_params.[N].type
    optional    string    body    参数类型：STRING、NUMBER
  --req_params.[N].valid_enable
    optional    integer    body    是否开启校验
    - 1：开启校验
    - 2：不开启校验
    默认为2
  --response_id
    optional    string    body    分组自定义响应ID
  --result_failure_sample
    optional    string    body    失败返回示例，描述API的异常返回信息。字符长度不超过20480
    > 中文字符必须为UTF-8或者unicode编码。
  --result_normal_sample
    optional    string    body    正常响应示例，描述API的正常返回信息。字符长度不超过20480
    > 中文字符必须为UTF-8或者unicode编码。
  --tags.[N]
    optional    array<string>    body    标签。
    包含一个服务名称标签和若干其它标签
    服务名称标签非必填，必须以APIG-SN-开头
    其它标签非必填，且不能以APIG-SN-开头
  --version
    optional    string    body    API的版本。字符长度不超过16
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateApi/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateApi/v1 --skeleton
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
      "remark": "描述",
      "req_method": "GET",
      "req_protocol": "HTTP",
      "req_uri": "/bechmark",
      "timeout": 3000,
      "url_domain": "apig.example.com:7443",
      "version": "v1",
      "vpc_info": {
        "vpc_id": "7efb2b91155a4f6a9f45c5c95a6e4950",
        "vpc_proxy_host": "www.example.com"
      },
      "vpc_status": 1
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
    "cors": false,
    "func_info": {
      "function_urn": "urn:fss:cn-north-7:73d69ae0cfcf460190522d06b60f05ad:function:default:auto_testfunc00000",
      "invocation_type": "async",
      "remark": "描述信息",
      "timeout": 3000,
      "version": "v1"
    },
    "group_id": "b9be707660c5406394f8973e087bae20",
    "match_mode": "NORMAL",
    "mock_info": {
      "remark": "描述信息",
      "result_content": "返回结果成功",
      "version": "v1"
    },
    "name": "api_name",
    "policy_functions": [
      {
        "backend_params": [
          {
            "location": "QUERY",
            "name": "backParamName",
            "origin": "REQUEST",
            "remark": "后端参数描述",
            "value": "paramName"
          }
        ],
        "conditions": [
          {
            "condition_origin": "param",
            "condition_type": "exact",
            "condition_value": "string",
            "req_param_name": "string"
          }
        ],
        "effect_mode": "ALL",
        "function_urn": "urn:fss:cn-north-7:73d69ae0cfcf460190522d06b60f05ad:function:default:auto_testfunc00000",
        "invocation_type": "async",
        "name": "string",
        "timeout": 3000,
        "version": "v1"
      }
    ],
    "policy_https": [
      {
        "backend_params": [
          {
            "location": "QUERY",
            "name": "backParamName",
            "origin": "REQUEST",
            "remark": "后端参数描述",
            "value": "paramName"
          }
        ],
        "conditions": [
          {
            "condition_origin": "param",
            "condition_type": "exact",
            "condition_value": "string",
            "req_param_name": "string"
          }
        ],
        "effect_mode": "ALL",
        "name": "policyHttpBackName",
        "req_method": "GET",
        "req_protocol": "HTTP",
        "req_uri": "/test",
        "timeout": 3000,
        "url_domain": "apig.example.com:7443",
        "vpc_info": {
          "vpc_id": "7efb2b91155a4f6a9f45c5c95a6e4950",
          "vpc_proxy_host": "www.example.com"
        },
        "vpc_status": 1
      }
    ],
    "policy_mocks": [
      {
        "backend_params": [
          {
            "location": "QUERY",
            "name": "backParamName",
            "origin": "REQUEST",
            "remark": "后端参数描述",
            "value": "paramName"
          }
        ],
        "conditions": [
          {
            "condition_origin": "param",
            "condition_type": "exact",
            "condition_value": "string",
            "req_param_name": "string"
          }
        ],
        "effect_mode": "ALL",
        "name": "string",
        "result_content": "返回结果成功"
      }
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
    "tags": [
      {}
    ],
    "type": 1,
    "version": "v1"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateApi/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "arrange_necessary": 2,
  "auth_opt": {
    "app_code_auth_type": "DISABLE"
  },
  "auth_type": "AUTHORIZER",
  "authorizer_id": "7f9dab147a414f35a19d158da62e5264",
  "backend_api": {
    "id": "4d476cef173141dda906cc403d38b69e",
    "register_time": "2020-06-01T06:24:22.216852274Z",
    "req_method": "GET",
    "req_protocol": "HTTPS",
    "req_uri": "/benchmark",
    "status": 1,
    "timeout": 5000,
    "update_time": "2020-06-01T06:24:22.216852456Z",
    "url_domain": "1.0.2.0:8086",
    "vpc_status": 2
  },
  "backend_params": [
    {
      "id": "6a2120394ce64072884de8927048f874",
      "location": "HEADER",
      "name": "backHeader",
      "origin": "REQUEST",
      "req_param_id": "4745504c444e44859e20eebf7b5b156d",
      "value": "header-demo"
    },
    {
      "id": "ffca0e79583c48c083dcd4e2bf727ed9",
      "location": "QUERY",
      "name": "backQuery",
      "origin": "REQUEST",
      "req_param_id": "6e936a3e99424847af219c1130795168",
      "value": "query_demo"
    },
    {
      "id": "5585d84f578445d78d3837cf7d5bc96e",
      "location": "HEADER",
      "name": "X-CONSTANT-HEADER",
      "origin": "CONSTANT",
      "remark": "constant_demo",
      "value": "demo"
    },
    {
      "id": "7df5d3cc7de547ba873edd59e73a1adc",
      "location": "HEADER",
      "name": "app-id",
      "origin": "SYSTEM",
      "remark": "调用者的应用id",
      "value": "$context.appId"
    }
  ],
  "backend_type": "HTTP",
  "cors": false,
  "group_id": "e49c87dd8a59496e8671fb0c5bad1114",
  "group_name": "APIGroup_demo",
  "id": "85dbde70780943768a2fb113a89df2c8",
  "match_mode": "NORMAL",
  "name": "api_name",
  "register_time": "2020-06-01T06:24:22.215840334Z",
  "remark": "API描述",
  "req_method": "GET",
  "req_params": [
    {
      "id": "6e936a3e99424847af219c1130795168",
      "location": "QUERY",
      "name": "query_demo",
      "required": 1,
      "type": "STRING",
      "valid_enable": 2
    },
    {
      "id": "4745504c444e44859e20eebf7b5b156d",
      "location": "HEADER",
      "name": "header-demo",
      "remark": "header remark",
      "required": 2,
      "type": "STRING",
      "valid_enable": 2
    }
  ],
  "req_protocol": "HTTPS",
  "req_uri": "/test",
  "response_id": "981e6c8f847f47199a9faf4409b751a5",
  "result_failure_sample": "失败返回示例",
  "result_normal_sample": "正常响应示例",
  "status": 1,
  "tags": [
    "webApi"
  ],
  "type": 1,
  "update_time": "2020-06-01T06:24:22.215840563Z",
  "version": "V0.0.1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
