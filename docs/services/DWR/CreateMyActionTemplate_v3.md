# CreateMyActionTemplate

创建第三方算子模板

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/myactiontemplates/{{template_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_name
    required    string    path    算子名称，名称必须以以third开头，只能由字母、数字、下划线和中划线组成，长度小于等于64个字符，且不能重名。
  --category
    required    string    body    必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于64个字符。
  --func_description.{*}
    required    string    body    算子描述。
    英文：长度最小为0，最长为256，可以是数字、大小写字母以及英文的逗号，句号，冒号，中划线,，下划线，空格。
    中文：长度最小为0，最长为256，可以是中文、数字、大小写字母以及中英文的逗号，句号，冒号，中划线，下划线，空格。
  --func_name.{*}
    required    string    body    算子名称。
    英文：必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于50个字符。
    中文：只能由中文、字母、数字、下划线和中划线组成，长度小于等于50个字符。
  --func_provider.{*}
    required    string    body    算子提供方。
    英文：必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于32个字符。
    中文：只能由中文、字母、数字、下划线和中划线组成，长度小于等于32个字符。
  --agency
    optional    string    body    serverless所需要委托名
  --app_urn
    optional    string    body    serverless算子应用程序urn
  --bill_value
    optional    number    body    Serverless计费单价
  --dynamic_source_definition.{*}
    optional    object    body    根据DWR自定义的函数模板创建属于用户的function，并指定该参数设置的参数值。
  --func_link.{*}
    optional    string    body    云市场链接。
    需要包含中文，
    长度最小为0，最长为512，须遵守http协议中定义的规则。
  --inputs.[N].constraints
    optional    object    body    约束条件有以下几种，一个输入参数对每一种条件都只能定义一个规则。约束的多个条件中只要有一条不满足，即将认定参数非法。
    equal：约定参数的value值必须等于特定值。
    valid_values：参数的有效值，定义一个数组。
    regex：参数需要满足某个正则条件，必须是字符串类型才可以进行匹配。
    invalid_values：参数的无效值范围，如果参数值定义在其中，将会认为无效而报错。
  --inputs.[N].default
    optional    string    body    默认值信息可在创建工作流实例时由外部输入替换；若未填写默认值，外部输入将必须填写这个参数的值。
    注：默认值的类型和定义的参数类型必须统一。如果出现不一致，解析器可能会进行自动转换而导致出现与预期不符合的情况。
  --inputs.[N].description
    optional    string    body    参数项描述信息。
  --inputs.[N].invisible
    optional    boolean    body    输入参数的invisible设置为true时，返回值为******。
  --inputs.[N].label
    optional    string    body    参数的标签，此处定义的标签可在创建堆栈时进行分类展示。
  --inputs.[N].parameter_name
    optional    string    body    输入参数名称，由小写字母、数字和中划线“-”组成
  --inputs.[N].parameter_value
    optional    string    body    Input结构体参数类型。支持string,integer,float,boolean,list,map
  --inputs.[N].template_parameter_name
    optional    string    body    当多个相同action template在一个工作流时，增加字段做国际化。
    由小写字母、数字和中划线“-”组成
  --inputs.[N].type
    optional    string    body    参数类型。可为string，integer，float，boolean，list，map。type为list类型时，value_type必填
  --inputs.[N].value_type
    optional    string    body    只支持string,integer,float
  --need_policy.[N].statement.[N].action.[N]
    optional    array<string>    body    授权项。指对资源的具体操作权限，不超过100个。
    - 格式为：服务名:资源类型:操作，例：vpc:ports:create。
    - 服务名为产品名称，例如ecs、evs和vpc等，服务名仅支持小写。 资源类型和操作没有大小写，要求支持通配符号*，无需罗列全部授权项。
    - 当自定义策略为委托自定义策略时，该字段值为： "Action": ["iam:agencies:assume"]。
  --need_policy.[N].statement.[N].resource.[N]
    optional    array<string>    body    资源。数组长度不超过10，每个字符串长度不超过128，规则如下：
    - 可填 * 的五段式：::::，例："obs:::bucket:*"。
    - region字段为*或用户可访问的region。service必须存在且resource属于对应service。
    - 当该自定义策略为委托自定义策略时，该字段类型为Object，值为："Resource": {"uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]}。
  --need_policy.[N].version
    optional    string    body    权限版本号。
    
    1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    
    1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
  --register_status
    optional    string    body    算子状态。初始创建时为init_created。申请提交时传入submit_approve。
    算子状态。申请提交时传入submit_approve。
```

## 请求示例

1. 执行 `hcloud DWR CreateMyActionTemplate/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR CreateMyActionTemplate/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": "value",
    "app_urn": "value",
    "bill_value": 1,
    "category": "value",
    "dynamic_source_definition": {
      "{*}": "value"
    },
    "func_description": {
      "{*}": "value"
    },
    "func_link": {
      "{*}": "value"
    },
    "func_name": {
      "{*}": "value"
    },
    "func_provider": {
      "{*}": "value"
    },
    "inputs": [
      {
        "constraints": "value",
        "default": "value",
        "description": "value",
        "invisible": true,
        "label": "value",
        "parameter_name": "value",
        "parameter_value": "value",
        "template_parameter_name": "value",
        "type": "value",
        "value_type": "value"
      }
    ],
    "need_policy": [
      {
        "statement": [
          {
            "action": [
              {}
            ],
            "resource": [
              {}
            ]
          }
        ],
        "version": "value"
      }
    ],
    "register_status": "value"
  },
  "path": {
    "project_id": "value",
    "template_name": "value"
  }
}
```

```bash
hcloud DWR CreateMyActionTemplate/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_name
    string    三方算子ID
  created_at
    string    三方算子创建的时间
  func_pkg_path
    string    签名OBS地址，用于上传中英文算子包
  func_logo_path.{*}
    string    签名OBS地址，用于上传中英文算子logo
  func_help_path.{*}
    string    签名OBS地址，用于上传中英文算子帮助文档
  func_test_report_path.{*}
    string    签名OBS地址，用于上传中英文算子测试报告
  func_opensource_notice_path.{*}
    string    签名OBS地址，用于上传中英文开源须知
  func_sla_path.{*}
    string    签名OBS地址，用于上传中英文服务协议材料
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
"HTTP/1.1 status_code  \nDate: date  \nContent-Length: length  \nX-Request-ID: obs request id \n \n{ \n    \"template_name\": \"test-with-dy-test-5\", \n    \"created_at\": \"2020-04-23T12:32:11.131Z\", \n    \"version\": \"1.0.0\" \n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
