# UpdateScheduledEvent

更新计划事件的执行开始时间。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cloud-phone/scheduled-events/{{event_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    required    string    path    计划事件id。
  --not_before
    required    string    body    计划执行开始时间，预约的时间需要比当前时间多5分钟以上，传空字符串表示立即执行。
```

## 请求示例

```bash
hcloud CPH UpdateScheduledEvent --cli-profile=profileName --project_id=value --event_id=value --not_before=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "95f25ae6120643ac9e0effd633b37b98"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
