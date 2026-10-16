# CreateLogStream

该接口用于创建某个指定日志组下的日志流

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups/{{log_group_id}}/streams`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    租户想创建的日志流所在的日志组的groupid，一般为36位字符串。
  --log_stream_name
    required    string    body    需要创建的日志流名称。
  --enterprise_project_name
    optional    string    body    企业项目名称
    >只能由中文、英文字母、数字、下划线、中划线组成，且不能使用任何大小写形式的“default”；
    描述不超过512个字符。
  --log_stream_name_alias
    optional    string    body    日志流名称别名
  --tags.[N].key
    optional    string    body    标签键
  --tags.[N].value
    optional    string    body    标签值
  --ttl_in_days
    optional    integer    body    日志存储时间
    说明：
    该参数仅对华东-上海一、华北-北京四、华南-广州用户开放。
```

## 请求示例

1. 执行 `hcloud LTS CreateLogStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateLogStream --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_name": "value",
    "log_stream_name": "value",
    "log_stream_name_alias": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl_in_days": 1
  },
  "path": {
    "log_group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS CreateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  log_stream_id
    string    创建的日志流的Id。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "log_stream_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to create log stream"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
