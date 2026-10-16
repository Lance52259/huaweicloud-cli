# ShowProjectAsyncStatusLogInfo

查询异步日志详情

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/async-status-log-detail`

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
hcloud FunctionGraph ShowProjectAsyncStatusLogInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_name
    string    日志组名称
  group_id
    string    日志组id
  stream_id
    string    日志流id
  stream_name
    string    日志流名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "xxx",
  "group_name": "xxx",
  "stream_id": "xxx",
  "stream_name": "xxx"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "FSS.0401",
  "error_msg": "invalid token"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
