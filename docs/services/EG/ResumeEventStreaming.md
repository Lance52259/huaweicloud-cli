# ResumeEventStreaming

操作事件流。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eventstreamings/operate/{{eventstreaming_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eventstreaming_id
    required    string    path    事件流ID
  --operation
    optional    string    body    操作类型
```

## 请求示例

```bash
hcloud EG ResumeEventStreaming --cli-profile=profileName --project_id=value --eventstreaming_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eventStreamingID
    string    事件流ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eventStreamingID": "23709d68-54d5-423b-a6be-03302e893152"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
