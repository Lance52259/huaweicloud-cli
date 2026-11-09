# ResetLinkAttributeAndStandard

关联属性与数据标准。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/standards/attribute`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --biz_type
    required    string    body    表类型，默认是TABLE_MODEL。
    枚举值：
      - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
      - AGGREGATION_LOGIC_TABLE: 汇总表
      - FACT_LOGIC_TABLE: 事实表
      - DIMENSION: 维度
      - DIMENSION_LOGIC_TABLE: 维度表
  --ids.[N]
    required    array<string>    body    属性ID列表，ID字符串。
  --stand_row_id
    required    string    body    关联的数据标准的ID，ID字符串。
  --table_id
    required    string    body    表ID，ID字符串。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ResetLinkAttributeAndStandard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ResetLinkAttributeAndStandard --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "biz_type": "TABLE_MODEL",
    "ids": [
      {}
    ],
    "stand_row_id": "string",
    "table_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ResetLinkAttributeAndStandard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.ids.[N]
    array<string>    属性ID列表，ID字符串。
  data.value.stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.table_id
    string    表ID，ID字符串。
  data.value.biz_type
    string    表类型，默认是TABLE_MODEL。
    枚举值：
      - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
      - AGGREGATION_LOGIC_TABLE: 汇总表
      - FACT_LOGIC_TABLE: 事实表
      - DIMENSION: 维度
      - DIMENSION_LOGIC_TABLE: 维度表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "biz_type": "TABLE_MODEL",
      "ids": [
        "873243083737899009"
      ],
      "stand_row_id": "873241295328616449",
      "table_id": "873243083737899008"
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
