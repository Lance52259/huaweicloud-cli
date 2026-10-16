# ShowVersionAlias

获取函数指定的版本别名信息。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/aliases/{{alias_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alias_name
    required    string    path    要查询的别名名称。
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
```

## 请求示例

```bash
hcloud FunctionGraph ShowVersionAlias --cli-profile=profileName --project_id=value --alias_name=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    要获取的别名名称。
  version
    string    别名对应的版本名称。
  description
    string    别名描述信息。
  last_modified
    string    别名最后修改时间。
  alias_urn
    string    版本别名唯一标识。
  additional_version_weights.{*}
    integer    百分比灰度配置信息
  additional_version_strategy.{*}.rules.[N].rule_type
    string    参数类型。
  additional_version_strategy.{*}.rules.[N].param
    string    规则参数名, 只支持大小写字母，数字，下划线，中划线。
  additional_version_strategy.{*}.rules.[N].op
    string    规则匹配操作符，目前仅需支持 = 或者in。
  additional_version_strategy.{*}.rules.[N].value
    string    规则值，如果op为in，则为逗号分隔的多值字符串
  additional_version_strategy.{*}.combine_type
    string    所有规则聚合方式。and：所有规则都满足，or：满足其中一个
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "additional_version_weights": {
    "v1": 10
  },
  "alias_urn": "urn:fss:xxxxxxxxxx: 7aad83af3e8d42e99ac194e8419e2c9b:function:default:test:!dev",
  "description": "my dev version",
  "last_modified": "2019-10-31T11:37:58+08:00",
  "name": "dev",
  "version": "latest"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "FSS.1053",
  "error_msg": "Not found the function alias"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
