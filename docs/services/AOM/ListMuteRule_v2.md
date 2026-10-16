# ListMuteRule

获取静默规则列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alert/mute-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud AOM ListMuteRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].create_time
    integer    创建时间。
  [N].desc
    string    规则描述。
  [N].match.[N].[N].key
    string    指定按照Metadata中的key进行匹配
  [N].match.[N].[N].operate
    string    指定匹配的方式：EXIST:存在，REGEX:正则，EQUALS:等于
  [N].match.[N].[N].value.[N]
    array<string>    要匹配的key对应的value，当operate为存在时，此值为空
  [N].mute_config.ends_at
    integer    静默规则结束时间
  [N].mute_config.scope.[N]
    array<integer>    当type为每周或者每月时，scope不能为空
  [N].mute_config.starts_at
    integer    静默规则开始时间
  [N].mute_config.type
    string    静默规则生效时间种类。FIXED：固定方式统计，DAILY：按日合计，WEEKLY：按周统计，MONTHLY：按月统计
  [N].name
    string    规则名称。名称包含大小写字母、数字、特殊字符（_）、不能以下划线开头或结尾，最大长度为100。
  [N].timezone
    string    时区。
  [N].update_time
    integer    修改时间。
  [N].user_id
    string    用户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "create_time": 1668147671966,
    "desc": "",
    "match": [
      [
        {
          "key": "event_severity",
          "operate": "EQUALS",
          "value": [
            "Info"
          ]
        }
      ]
    ],
    "mute_config": {
      "ends_at": 86399,
      "scope": [],
      "starts_at": 0,
      "type": "DAILY"
    },
    "name": "32255",
    "timezone": "xxx",
    "update_time": 1668147671966,
    "user_id": "2a473356cca5487f8373be891bffc1cf"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
