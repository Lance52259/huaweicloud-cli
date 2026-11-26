# ShowAiFirewallConfig

查询大模型防火墙配置信息，包括防火墙AK、SK和应用ID。当未配置时返回空配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/plugin/firewall`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud HSS ShowAiFirewallConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_id
    string    **参数解释**:
    防火墙AK（Access Key），用于身份标识
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  source_secret
    string    **参数解释**:
    防火墙SK（Secret Key），用于签名认证，解密返回
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  app_id
    string    **参数解释**:
    应用ID，标识接入防火墙的应用
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "a1b2c3d4-e5f6-4789-9abc-def012345678",
  "source_id": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4",
  "source_secret": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
