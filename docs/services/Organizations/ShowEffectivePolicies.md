# ShowEffectivePolicies

查询指定策略类型和账号的有效策略信息。当前此接口不支持查询服务控制策略（service_control_policy）。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/entities/effective-policies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --entity_id
    required    string    query    账号的唯一标识符（ID）。当前还不支持指定根、组织单元。
  --policy_type
    required    string    query    策略类型的名称，tag_policy标签策略。
```

## 请求示例

```bash
hcloud Organizations ShowEffectivePolicies --cli-profile=profileName --entity_id=value --policy_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  last_updated_at
    string    有效策略最后更新时间。
  policy_content
    string    有效策略文本内容。
  policy_type
    string    策略类型的名称。tag_policy标签策略。
  entity_id
    string    根、组织单元或账号的唯一标识符（ID）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entity_id": "c2acfcdf5fc7461a88f20094963e56c8",
  "last_updated_at": "2023-01-11T11:00:00Z",
  "policy_content": "{\"tags\":{\"color\":{\"tag_value\":[],\"tag_key\":\"Color\",\"enforced_for\":[\"iam:policy\"]},\"key_string\":{\"tag_value\":[\"AA\",\"BB\",\"cc\"],\"tag_key\":\"key_String\",\"enforced_for\":[\"iam:policy\"]},\"project\":{\"tag_value\":[\"Maintenance\",\"Escalations\"],\"tag_key\":\"Project\"}}}",
  "policy_type": "tag_policy"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
