# DeleteLogStream

该接口用于删除指定日志组下的指定日志流。当该日志流配置了日志转储，需要取消日志转储后才可删除。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    租户想删除的日志流所在的日志组的groupid，一般为36位字符串。
  --log_stream_id
    required    string    path    需要删除的日志流ID，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
```

## 请求示例

```bash
hcloud LTS DeleteLogStream --cli-profile=profileName --project_id=value --log_group_id=value --log_stream_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0011",
  "error_msg": "The resource id is invalid or missing"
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
  "error_code": "LTS.0203",
  "error_msg": "Failed to delete log stream"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
