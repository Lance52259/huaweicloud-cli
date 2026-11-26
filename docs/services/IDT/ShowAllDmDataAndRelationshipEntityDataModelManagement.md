# ShowAllDmDataAndRelationshipEntityDataModelManagement

Get information about all data model and relationship entity

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`GET /rdm_{{appName}}_app/services/rdm/basic/api/DataModelManagement/getAllDMDataAndRelationshipEntity`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --appName
    required    string    path    appName
```

## 请求示例

```bash
hcloud IDT ShowAllDmDataAndRelationshipEntityDataModelManagement --cli-profile=profileName --appName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].applicationNameEn
    string    所属应用英文名称
  [N].description
    string    中文描述
  [N].descriptionEn
    string    英文描述
  [N].entityClass
    string    类型
  [N].entityNumber
    string    模型编码
  [N].entityType
    string    实体类型
  [N].id
    string    ID
  [N].innerModel
    boolean    是否内部模型
  [N].modelType
    string    模型类型
  [N].name
    string    中文名称
  [N].nameEn
    string    英文名称
  [N].parentId
    string    父类ID
  [N].parentName
    string    父名称
  [N].tableName
    string    表名称
  [N].typeDefinitionId
    integer    类型定义ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "applicationNameEn": "string",
    "description": "string",
    "descriptionEn": "string",
    "entityClass": "string",
    "entityNumber": "string",
    "entityType": "string",
    "id": "string",
    "innerModel": true,
    "modelType": "string",
    "name": "string",
    "nameEn": "string",
    "parentId": "string",
    "parentName": "string",
    "tableName": "string",
    "typeDefinitionId": 0
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
