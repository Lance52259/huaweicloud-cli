# SearchByNameEnDataModelManagement

根据实体名称查询实体信息

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/DataModelManagement/getDMEntityByNameEn`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.entityNameEn
    optional    string    body    模型英文名称
  --params.holderType
    optional    string    body    持有类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT SearchByNameEnDataModelManagement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SearchByNameEnDataModelManagement --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "entityNameEn": "string",
      "holderType": "INTERFACE"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT SearchByNameEnDataModelManagement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applicationNameEn
    string    所属应用英文名称
  description
    string    中文描述
  descriptionEn
    string    英文描述
  entityClass
    string    类型
  entityNumber
    string    模型编码
  entityType
    string    实体类型
  id
    string    ID
  innerModel
    boolean    是否内部模型
  modelType
    string    模型类型
  name
    string    中文名称
  nameEn
    string    英文名称
  parentId
    string    父类ID
  parentName
    string    父名称
  tableName
    string    表名称
  typeDefinitionId
    integer    类型定义ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
