# CreateVersionAlias

创建函数灰度版本别名。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/aliases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --name
    required    string    body    别名名称。
  --version
    required    string    body    别名对应的版本名称。
  --additional_version_strategy.{*}.combine_type
    optional    string    body    所有规则聚合方式。and：所有规则都满足，or：满足其中一个
  --additional_version_strategy.{*}.rules.[N].op
    optional    string    body    规则匹配操作符，目前仅需支持 = 或者in。
  --additional_version_strategy.{*}.rules.[N].param
    optional    string    body    规则参数名, 只支持大小写字母，数字，下划线，中划线。
  --additional_version_strategy.{*}.rules.[N].rule_type
    optional    string    body    参数类型。
  --additional_version_strategy.{*}.rules.[N].value
    optional    string    body    规则值，如果op为in，则为逗号分隔的多值字符串
  --additional_version_weights.{*}
    optional    integer    body    百分比灰度配置信息
  --description
    optional    string    body    别名描述信息。
```

## 请求示例

1. 执行 `hcloud FunctionGraph CreateVersionAlias --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateVersionAlias --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_version_strategy": {
      "{*}": {
        "combine_type": "value",
        "rules": [
          {
            "op": "value",
            "param": "value",
            "rule_type": "value",
            "value": "value"
          }
        ]
      }
    },
    "additional_version_weights": {
      "{*}": 1
    },
    "description": "value",
    "name": "value",
    "version": "value"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph CreateVersionAlias --cli-profile=profileName --cli-jsonInput=request.json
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
  "alias_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:xxxxx:!a1",
  "description": "",
  "last_modified": "2019-10-31T11:37:58+08:00",
  "name": "a1",
  "version": "latest"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
