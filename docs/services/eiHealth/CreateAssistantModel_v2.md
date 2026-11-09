# CreateAssistantModel

创建助手模型。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/model-vendors/{{vendor_id}}/models`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
    required    boolean    body    **参数解释**：
    是否支持思维链。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持思维链
    * false：不支持思维链
    **默认取值**：
    不涉及
  --function_call
    required    boolean    body    **参数解释**：
    是否支持工具调用。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持工具调用
    * false：不支持工具调用
    **默认取值**：
    不涉及
  --model_service_api
    required    string    body    **参数解释**：
    模型服务API地址。
    **约束限制**：
    不涉及
    **取值范围**：
    以http://或https://开头的有效API地址。
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    模型名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持中英文、数字及 ._-，仅支持中英文、数字开头结尾，长度2-64。
    **默认取值**：
    不涉及
  --service_name
    required    string    body    **参数解释**：
    服务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持中英文、数字及 ._-，仅支持中英文、数字开头结尾，长度2-64。
    **默认取值**：
    不涉及
  --type
    required    string    body    **参数解释**：
    模型类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * chat：文本对话模型
    * embedding：嵌入模型
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    模型描述。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[0-1000]。
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateAssistantModel/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateAssistantModel/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "chain_of_thought": true,
    "description": "model desc",
    "function_call": true,
    "model_service_api": "https://appstage.cloud.com/v1/xxx",
    "name": "name_en",
    "service_name": "deepseek",
    "type": "string"
  },
  "path": {
    "project_id": "value",
    "vendor_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateAssistantModel/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    **参数解释**：
    助手模型ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
