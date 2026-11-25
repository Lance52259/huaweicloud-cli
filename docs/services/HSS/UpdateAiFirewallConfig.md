# UpdateAiFirewallConfig

配置大模型防火墙，包括防火墙AK、SK和应用ID。SK加密存储，AK明文存储。
当三个参数都为空时，删除已有配置。


- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/ai/plugin/firewall`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    body    **参数解释**:
    应用ID，标识接入防火墙的应用
    **约束限制**:
    非必填，但配置防火墙检测时需要与source_id、source_secret同时配置
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --source_id
    optional    string    body    **参数解释**:
    防火墙AK（Access Key），用于身份标识，明文传入，加密存储
    **约束限制**:
    非必填，但配置防火墙检测时需要与source_secret、app_id同时配置
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --source_secret
    optional    string    body    **参数解释**:
    防火墙SK（Secret Key），用于签名认证，明文传入，加密存储
    **约束限制**:
    非必填，但配置防火墙检测时需要与source_id、app_id同时配置
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS UpdateAiFirewallConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
