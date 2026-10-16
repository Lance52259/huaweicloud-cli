# UpdateAssistantModel

更新助手模型。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/model-vendors/{{vendor_id}}/models/{{model_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model_id
    required    string    path    **参数解释**：
    模型ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --vendor_id
    required    string    path    **参数解释**：
    模型供应商ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --chain_of_thought
    optional    boolean    body    **参数解释**：
    是否支持思维链。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持思维链
    * false：不支持思维链
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    模型供应商描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --function_call
    optional    boolean    body    **参数解释**：
    是否支持工具调用。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持工具调用
    * false：不支持工具调用
    **默认取值**：
    不涉及
  --model_service_api
    optional    string    body    **参数解释**：
    模型服务API地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    optional    string    body    **参数解释**：
    模型名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持中英文、数字及 ._-，仅支持中英文、数字开头结尾，长度2-64。
    **默认取值**：
    不涉及
  --service_name
    optional    string    body    **参数解释**：
    服务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持中英文、数字及 ._-，仅支持中英文、数字开头结尾，长度2-64。
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud eiHealth UpdateAssistantModel/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UpdateAssistantModel/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "chain_of_thought": true,
    "description": "value",
    "function_call": true,
    "model_service_api": "value",
    "name": "value",
    "service_name": "value"
  },
  "path": {
    "model_id": "value",
    "project_id": "value",
    "vendor_id": "value"
  }
}
```

```bash
hcloud eiHealth UpdateAssistantModel/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
