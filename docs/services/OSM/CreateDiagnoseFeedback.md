# CreateDiagnoseFeedback

用户反馈是否有帮助

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`POST /v2.0/servicerequest/diagnose/feedback`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_helpful
    required    boolean    body    是否有帮助
  --type
    required    integer    body    任务类型，例如 ecs诊断任务 1，rds诊断任务 2
  --content
    optional    string    body    反馈内容
```

## 请求示例

```bash
hcloud OSM CreateDiagnoseFeedback --cli-profile=profileName --is_helpful=true --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
