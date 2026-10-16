# ListAssistantModels

获取供应商模型列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/model-vendors/{{vendor_id}}/models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --sort_dir
    optional    string    query    **参数解释**：
    排序方向。
    **约束限制**：
    不涉及
    **取值范围**：
    - acs：升序
    - desc：降序
    **默认取值**：
    desc
  --sort_key
    optional    string    query    **参数解释**：
    排序规则，目前默认创建时间降序。
    **约束限制**：
    不涉及
    **取值范围**：
      * service_name：服务名称
      * name：模型名称
      * type：模型类型
      * update_time：修改时间
    **默认取值**：
    update_time
```

## 请求示例

```bash
hcloud eiHealth ListAssistantModels/v2 --cli-profile=profileName --project_id=value --vendor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  assistant_models.[N].id
    string    **参数解释**：
    模型供应商ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].service_name
    string    **参数解释**：
    服务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].name
    string    **参数解释**：
    模型名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].type
    string    **参数解释**：
    模型类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * CHAT：文本对话模型
    * EMBEDDING：嵌入模型
    **默认取值**：
    不涉及
  assistant_models.[N].model_service_api
    string    **参数解释**：
    模型服务API地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].function_call
    boolean    **参数解释**：
    是否支持工具调用。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持工具调用
    * false：不支持工具调用
    **默认取值**：
    不涉及
  assistant_models.[N].chain_of_thought
    boolean    **参数解释**：
    是否支持思维链。
    **约束限制**：
    不涉及
    **取值范围**：
    * true：支持思维链
    * false：不支持思维链
    **默认取值**：
    不涉及
  assistant_models.[N].creator
    string    **参数解释**：
    模型创建人。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].creator_id
    string    **参数解释**：
    模型创建人ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].create_time
    string    **参数解释**：
    模型创建时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].update_time
    string    **参数解释**：
    模型修改时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assistant_models.[N].description
    string    **参数解释**：
    模型描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  count
    integer    **参数解释**：
    供应商模型个数。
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
  "assistant_models": [
    {
      "chain_of_thought": true,
      "create_time": "2025-01-28T02:34:36Z",
      "creator": "creator",
      "creator_id": "d4a6-4b3c-a1b2-cdef1234567-85e9b7c3f",
      "function_call": false,
      "id": "5e9b7c3f-d4a6-4b3c-a1b2-cdef12345678",
      "model_service_api": "https://appstage.cloud.com/v1/xxx",
      "name": "deepseek-chat",
      "service_name": "deepseek",
      "type": "CHAT",
      "update_time": "2025-01-30T02:34:36Z"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
