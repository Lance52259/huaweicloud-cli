# ListUserEventsLtsConfigurations

查询用户事件LTS配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/user-events/lts-configurations`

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
hcloud Workspace ListUserEventsLtsConfigurations --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable
    boolean    是否启用日志流LTS。
  log_group_id
    string    日志组id。
  log_stream_id
    string    日志流id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable": true,
  "log_group_id": "e56e2131-8fa5-42dc-8f26-17b18fd3ec9e",
  "log_stream_id": "049a351d-5164-4bb2-af41-b7e3f3437c80"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
