# ListLogStream

该接口用于查询指定日志组下的所有日志流信息。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/groups/{{log_group_id}}/streams`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    租户想查询的日志流所在的日志组的groupid，一般为36位字符串。
```

## 请求示例

```bash
hcloud LTS ListLogStream --cli-profile=profileName --project_id=value --log_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_streams": [
    {
      "creation_time": 1630549842955,
      "filter_count": 0,
      "log_stream_id": "c54dbc58-0fd8-48ed-b007-6d54981427a7",
      "log_stream_name": "lts-stream-02kh"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0003",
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
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
