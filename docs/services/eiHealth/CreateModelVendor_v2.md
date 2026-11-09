# CreateModelVendor

创建模型供应商。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/model-vendors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    required    string    body    **参数解释**：
    鉴权类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * api_key：API Key
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    模型供应商名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持中英文、数字、下划线、中划线、空格，长度2-64。
    **默认取值**：
    不涉及
  --name_en
    required    string    body    **参数解释**：
    模型供应商英文名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持英文、数字、下划线、中划线、空格，长度2-64。
    **默认取值**：
    不涉及
  --auth_info.ak
    optional    string    body    **参数解释**：
    ak。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  --auth_info.api_key
    optional    string    body    **参数解释**：
    api_key。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  --auth_info.sk
    optional    string    body    **参数解释**：
    sk。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateModelVendor/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateModelVendor/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_info": {
      "ak": "string",
      "api_key": "string",
      "sk": "string"
    },
    "auth_type": "api_key",
    "description": "model vendor desc",
    "name": "name",
    "name_en": "name_en"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateModelVendor/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    **参数解释**：
    模型供应商ID。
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
