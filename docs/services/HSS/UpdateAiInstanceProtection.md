# UpdateAiInstanceProtection

开启或关闭智能体的安全防护。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/ai/instances/protection`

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
  --agent_id_list.[N]
    required    array<string>    body    需要修改防护状态的OpenClaw智能体ID列表
    **约束限制**：
    - 单次最多50个
    **取值范围**：
    智能体实例的agent_id
  --status
    required    string    body    **参数解释**:
    目标防护状态
    **取值范围**:
    - open：开启防护
    - close：关闭防
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS UpdateAiInstanceProtection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateAiInstanceProtection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "status": "open"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS UpdateAiInstanceProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].agent_id
    string    **参数解释**：
    智能体ID
    **取值范围**：
    字符长度为1-128位
  results.[N].succeed
    boolean    **参数解释**：
    处理是否成功
    **取值范围**：
    - true：成功
    - false：失败
  results.[N].error_msg
    string    **参数解释**：
    错误消息，仅失败时返回
    **取值范围**：
    字符长度为0-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "agent_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "succeed": true
    },
    {
      "agent_id": "yyyyy266c14ae489fa6549827f03yyyyy",
      "error_msg": "agent not found",
      "succeed": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
