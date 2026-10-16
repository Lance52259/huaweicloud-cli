# ListNotifyEvent

查询消息订阅功能板块, SMN主题的所有订阅事件。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notification/event`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
```

## 请求示例

```bash
hcloud MPC ListNotifyEvent --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event_name.[N]
    array<string>    事件名称
  total
    integer    点播通知事件总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event_name": [
    "TranscodeComplete",
    "TranscodeStart",
    "ThumbnailComplete",
    "RemuxComplete",
    "AnimatedGraphicsComplete",
    "ParseComplete",
    "EditingComplete"
  ],
  "total": 7
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10208",
  "error_msg": "Failed to verify the tenant ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
