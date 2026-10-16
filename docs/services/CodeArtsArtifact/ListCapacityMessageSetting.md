# ListCapacityMessageSetting

查询租户容量消息通知设置，包含容量阈值和是否启用邮件通知等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/capacity-notice/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListCapacityMessageSetting --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.capacity_threshold
    integer    **参数解释**:
    容量阈值。
    **取值范围**:
    不涉及。
  result.message_type
    integer    **参数解释**:
    消息类型。
    **取值范围**:
    不涉及。
  result.is_mail_enabled
    integer    **参数解释**:
    是否启用邮件。
    **取值范围**:
    不涉及。
  result.is_sms_enabled
    integer    **参数解释**:
    是否启用短信。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "capacity_threshold": 0,
    "is_mail_enabled": 0,
    "is_sms_enabled": 0,
    "message_type": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
