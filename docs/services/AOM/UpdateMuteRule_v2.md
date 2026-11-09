# UpdateMuteRule

修改静默规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/alert/mute-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --match.[N].[N].key
    required    string    body    指定按照Metadata中的key进行匹配
  --match.[N].[N].operate
    required    string    body    指定匹配的方式：EXIST:存在，REGEX:正则，EQUALS:等于
  --mute_config.starts_at
    required    integer    body    静默规则开始时间
  --mute_config.type
    required    string    body    静默规则生效时间种类。FIXED：固定方式统计，DAILY：按日合计，WEEKLY：按周统计，MONTHLY：按月统计
  --name
    required    string    body    规则名称。名称包含大小写字母、数字、特殊字符（_）、不能以下划线开头或结尾，最大长度为100。
  --create_time
    optional    integer    body    创建时间。
  --desc
    optional    string    body    规则描述。
  --match.[N].[N].value.[N]
    optional    array<string>    body    要匹配的key对应的value，当operate为存在时，此值为空
  --mute_config.ends_at
    optional    integer    body    静默规则结束时间
  --mute_config.scope.[N]
    optional    array<integer>    body    当type为每周或者每月时，scope不能为空
  --timezone
    optional    string    body    时区。
  --update_time
    optional    integer    body    修改时间。
  --user_id
    optional    string    body    用户ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM UpdateMuteRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM UpdateMuteRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time": 0,
    "desc": "string",
    "match": [
      {
        "key": "string",
        "operate": "EQUALS",
        "value": [
          {}
        ]
      }
    ],
    "mute_config": {
      "ends_at": 0,
      "scope": [
        {}
      ],
      "starts_at": 0,
      "type": "FIXED"
    },
    "name": "string",
    "timezone": "string",
    "update_time": 0,
    "user_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM UpdateMuteRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.08012003",
  "error_msg": "request insertParma probably has error",
  "error_type": "PARAM_INVALID",
  "trace_id": ""
}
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
