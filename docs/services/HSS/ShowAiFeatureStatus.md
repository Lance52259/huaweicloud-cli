# ShowAiFeatureStatus

查询AI Defender各产品特性的开关状态，包括AI Defender白名单开关、AgentArts开关、OfficeAce开关和OpenClaw开关。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/feature/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowAiFeatureStatus --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ai_defender
    string    **参数解释**:
    AI Defender白名单开关状态
    **取值范围**:
    - not_enabled：该Region已上线AI Defender，但该客户未开通，需显示引导页面
    - enabled：该Region已上线AI Defender，并且该客户已开通
  agentarts
    string    **参数解释**:
    AgentArts开关状态
    **取值范围**:
    - not_available：该Region未上线AgentArts，不显示AgentArts任何内容
    - not_enabled：该Region已上线AgentArts，但该客户未开通
    - enabled：该Region已上线AgentArts，并且该客户已开通
  officeace
    string    **参数解释**:
    OfficeAce开关状态
    **取值范围**:
    - not_available：该Region未上线OfficeAce，不显示OfficeAce任何内容
    - not_enabled：该Region已上线OfficeAce，但该客户未开通
    - enabled：该Region已上线OfficeAce，并且该客户已开通
  openclaw
    string    **参数解释**:
    OpenClaw开关状态
    **取值范围**:
    - not_available：该Region未上线OpenClaw
    - enabled：该Region已上线OpenClaw
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agentarts": "enabled",
  "ai_defender": "enabled",
  "officeace": "not_available",
  "openclaw": "enabled"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
