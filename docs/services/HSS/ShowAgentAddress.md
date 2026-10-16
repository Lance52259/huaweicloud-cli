# ShowAgentAddress

集群公网接入方式网络配置信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/multi-cloud/agent-network`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud HSS ShowAgentAddress --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  anp_address
    string    **参数解释**：
    pod_lb地址
    **取值范围**：
    字符长度1-256位
  region_id
    string    **参数解释**：
    region_id标识
    **取值范围**：
    字符长度1-128位
  agent_address
    string    **参数解释**：
    公网接入agent地址
    **取值范围**：
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_address": "100.xx.xx.xx",
  "anp_address": "100.xx.xx.xx",
  "region_id": "cn-north-7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
