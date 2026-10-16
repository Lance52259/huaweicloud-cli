# ShowSystemTemplateDetail

本接口用于按名称查询系统内置算子详情。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/actiontemplate/{{template_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_name
    required    string    path    系统算子模板名称.。名称必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于64个字符，且不能重名。
```

## 请求示例

```bash
hcloud DWR ShowSystemTemplateDetail/v3 --cli-profile=profileName --project_id=value --template_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provided_actions.[N].template_name
    string    算子模板名称。
  provided_actions.[N].category
    string    分类。默认分类为FileProcess,MediaProcess,ImageProcess,ContentReview,NotificationProcess,VoiceInteraction
  provided_actions.[N].create_time
    string    创建时间。
  provided_actions.[N].last_modify_time
    string    最近修改时间。
  provided_actions.[N].inputs.[N].parameter_name
    string    输入参数名称，由小写字母、数字和中划线“-”组成
  provided_actions.[N].inputs.[N].type
    string    参数类型。可为string，integer，float，boolean，list，map。type为list类型时，value_type必填
  provided_actions.[N].inputs.[N].value_type
    string    只支持string,integer,float
  provided_actions.[N].inputs.[N].template_parameter_name
    string    当多个相同action template在一个工作流时，增加字段做国际化。
    由小写字母、数字和中划线“-”组成
  provided_actions.[N].inputs.[N].parameter_value
    string    Input结构体参数类型。支持string,integer,float,boolean,list,map
  provided_actions.[N].inputs.[N].description
    string    参数项描述信息。
  provided_actions.[N].inputs.[N].default
    string    默认值信息可在创建工作流实例时由外部输入替换；若未填写默认值，外部输入将必须填写这个参数的值。
    注：默认值的类型和定义的参数类型必须统一。如果出现不一致，解析器可能会进行自动转换而导致出现与预期不符合的情况。
  provided_actions.[N].inputs.[N].label
    string    参数的标签，此处定义的标签可在创建堆栈时进行分类展示。
  provided_actions.[N].inputs.[N].constraints
    object    约束条件有以下几种，一个输入参数对每一种条件都只能定义一个规则。约束的多个条件中只要有一条不满足，即将认定参数非法。
    equal：约定参数的value值必须等于特定值。
    valid_values：参数的有效值，定义一个数组。
    regex：参数需要满足某个正则条件，必须是字符串类型才可以进行匹配。
    invalid_values：参数的无效值范围，如果参数值定义在其中，将会认为无效而报错。
  provided_actions.[N].inputs.[N].invisible
    boolean    输入参数的invisible设置为true时，返回值为******。
  provided_actions.[N].dynamic_source_definition.{*}
    object    可修改参数引用
  provided_actions.[N].need_policy.[N].version
    string    权限版本号。
    
    1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    
    1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
  provided_actions.[N].need_policy.[N].statement.[N].action.[N]
    array<string>    授权项。指对资源的具体操作权限，不超过100个。
    - 格式为：服务名:资源类型:操作，例：vpc:ports:create。
    - 服务名为产品名称，例如ecs、evs和vpc等，服务名仅支持小写。 资源类型和操作没有大小写，要求支持通配符号*，无需罗列全部授权项。
    - 当自定义策略为委托自定义策略时，该字段值为： "Action": ["iam:agencies:assume"]。
  provided_actions.[N].need_policy.[N].statement.[N].resource.[N]
    array<string>    资源。数组长度不超过10，每个字符串长度不超过128，规则如下：
    - 可填 * 的五段式：::::，例："obs:::bucket:*"。
    - region字段为*或用户可访问的region。service必须存在且resource属于对应service。
    - 当该自定义策略为委托自定义策略时，该字段类型为Object，值为："Resource": {"uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]}。
  provided_actions.[N].provider_name
    string    算子提供方名称。
  provided_actions.[N].is_uploaded_func_pkg
    boolean    是否上传了算子包
  provided_actions.[N].func_pkg_endpoint
    string    上传算子包的临时签名URL地址，用于上传算子包。
  provided_actions.[N].upload_func_pkg_size
    integer    上传算子包的大小。小于100M
  provided_actions.[N].upload_func_pkg_etag
    string    上传算子包的etag。
  provided_actions.[N].register_status
    string    init_created新建，submit_approve等待审核，deprecate_approve申请禁用
  provided_actions.[N].description
    string    描述。
  provided_actions.[N].function_template
    string    函数URN
  provided_actions.[N].provider_domainid
    string    算子提供方IAM DomainID
  provided_actions.[N].provider_userid
    string    算子提供方IAM UserID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK  \nDate: Thu, 27 Aug 2020 12:38:10 GMT  \nContent-Length: 100  \nX-Request-ID: 6a63a18b8bab40ffb71ebd9cb80d0085 \n{ \n    \"agencies\": [{ \n        \"created_time\": \"\u003ctimestamp\u003e\", // 创建时间。\n        \"last_modify_time\": \"\u003ctimestamp\u003e\", // 最近修改时间。\n        \"agency_id\": \"0760a9e2a60026664f1fc0031f9f205e\", // 委托方帐号ID。\n        \"agency_name\": \"IAMAgency\", // 委托名。\n        \"agency_duration\": \"FOREVER\", // 委托的期限。取值为\"FOREVER\"或“null”表示委托的期限为永久，取值为\"ONEDAY\"表示委托的期限为一天。\n        \"trust_domain_name\": \"op_svc_obs\", // 被委托方帐号名。\n        \"role_id\": \"40dd08a0e4dd4d5eb24e21fd1de87c1a\", // 权限ID。\n        \"role_dependent_by_function\": \"oef-funcube-mpc-thumbnail_1bf94210fe86a9b0f95f057f\", // 权限使用的依赖函数。\n        \"role_remark_name\": \"mpc\", // 权限备注名。\n        \"role_remark_type\": \"AX\" //权限的备注模式：AX表示在domain层显示。XA表示在project层显示。AA表示在domain和project层均显示。XX表示在domain和project层均不显示。\n    }] \n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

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
