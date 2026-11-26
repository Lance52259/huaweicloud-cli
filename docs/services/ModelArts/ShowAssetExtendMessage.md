# ShowAssetExtendMessage

查询资产扩展信息接口用于在ModelArts平台上获取指定资产README文件中的YAML内容。
该接口适用于以下场景：当用户需要查看预置资产的扩展元数据信息时，可以通过此接口解析README中的YAML片段并返回。使用该接口的前提条件是用户已具备项目访问权限，并已知目标资产ID。平台将根据资产ID读取对应README文件，解析其中的YAML内容后以JSON格式返回。若资产不存在、资产非预置资产、README文件未找到或用户无权限操作，接口将返回相应的错误信息或空数据。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/assets/{{asset_id}}/extend-message`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    **参数解释**：资产id。
    **约束限制**：1-36字符，英文字母，数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts ShowAssetExtendMessage --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}
    object    资产在README中的扩展内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "basic_info": [
    {
      "key": "model_type",
      "title": "模型类型",
      "value": "图像理解"
    },
    {
      "key": "support_language",
      "title": "支持语种",
      "value": "30+语言"
    },
    {
      "key": "input_type",
      "title": "输入类型",
      "value": "文本+图像"
    },
    {
      "key": "output_type",
      "title": "输出类型",
      "value": "文本"
    },
    {
      "key": "parameter_size",
      "title": "参数大小",
      "value": "30B"
    },
    {
      "key": "context_size",
      "title": "上下文长度",
      "value": "32K"
    }
  ],
  "infer_feature": [
    {
      "card_specification": "Snt9b1/Snt9b2/Snt9b3",
      "features": [
        {
          "group": "inference_precision",
          "group_name": "推理精度",
          "icon": "asset-detail/modeldeploy-fp16.svg",
          "title": "推理精度",
          "value": "INT8"
        },
        {
          "group": "inference_framework",
          "group_name": "推理框架",
          "value": "Ascend-vLLM"
        },
        {
          "group": "card_type",
          "group_name": "卡类型",
          "value": "Snt9b1/Snt9b2/Snt9b3"
        },
        {
          "group": "card_num",
          "group_name": "起推卡数",
          "value": "2"
        }
      ]
    }
  ],
  "model_capability": [
    {
      "title": "非思考",
      "value": "支持"
    },
    {
      "title": "前缀缓存",
      "value": "支持"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
