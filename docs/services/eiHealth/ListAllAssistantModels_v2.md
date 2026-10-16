# ListAllAssistantModels

获取模型列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/assistant-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --chain_of_thought
    optional    boolean    query    **参数解释**：
    是否支持思维链。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持思维链
    * false：不支持思维链
    **默认取值**：
    不涉及
  --function_of_call
    optional    boolean    query    **参数解释**：
    是否支持工具调用。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持工具调用
    * false：不支持工具调用
    **默认取值**：
    不涉及
  --status
    optional    string    query    **参数解释**：
    模型服务状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * available：已接入
    * unavailable：未接入
    **默认取值**：
    不涉及
  --type
    optional    string    query    **参数解释**：
    模型类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * chat：文本对话模型
    * embedding：嵌入式模型
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud eiHealth ListAllAssistantModels/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListAllAssistantModels/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "chain_of_thought": true,
    "function_of_call": true,
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud eiHealth ListAllAssistantModels/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vendors.[N].vendor_name
    string    **参数解释**：
    模型供应商名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  vendors.[N].vendor_type
    string    **参数解释**：
    模型供应商类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * SYSTEM：预置供应商
    * CUSTOM：自定义供应商
    **默认取值**：
    不涉及
  vendors.[N].models.[N].id
    string    **参数解释**：
    模型供应商ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  vendors.[N].models.[N].type
    string    **参数解释**：
    模型类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * CHAT：文本对话模型
    * EMBEDDING：嵌入模型
    **默认取值**：
    不涉及
  vendors.[N].models.[N].service_name
    string    **参数解释**：
    服务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  vendors.[N].models.[N].function_call
    boolean    **参数解释**：
    是否支持工具调用。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持工具调用
    * false：不支持工具调用
    **默认取值**：
    不涉及
  vendors.[N].models.[N].chain_of_thought
    boolean    **参数解释**：
    是否支持思维链。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持思维链
    * false：不支持思维链
    **默认取值**：
    不涉及
  count
    integer    **参数解释**：
    供应商个数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "vendors": [
    {
      "models": [
        {
          "chain_of_thought": true,
          "function_call": false,
          "id": "5e9b7c3f-d4a6-4b3c-a1b2-cdef12345678",
          "service_name": "deepseek",
          "type": "CHAT"
        }
      ],
      "vendor_name": "deepseek-chat",
      "vendor_type": "SYSTEM"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
