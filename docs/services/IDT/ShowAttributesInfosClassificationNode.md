# ShowAttributesInfosClassificationNode

数据实例获取节点属性以及父属性节点

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/ClassificationNode/getAttributesInfos/{{pageSize}}/{{curPage}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --curPage
    required    integer    path    当前页
  --pageSize
    required    integer    path    每页大小
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --applicationId
    optional    string    body    应用ID
  --params.conditions.[N].conditionName
    optional    string    body    条件名-实体对象属性名
  --params.conditions.[N].conditionValue
    optional    string    body    查询条件值(已过时)
  --params.conditions.[N].conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --params.conditions.[N].conditions.[N]
    optional    array<string>    body    查询条件列表。
  --params.conditions.[N].ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --params.conditions.[N].joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --params.conditions.[N].joiner
    optional    string    body    是否忽略大小写，默认为否
  --params.conditions.[N].operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --params.conditions.[N].preCondition
    optional    string    body    当前condition对象的上一层级
  --params.decrypt
    optional    boolean    body    是否加密
  --params.entityType
    optional    string    body    实体类型
  --params.filter.conditionName
    optional    string    body    条件名-实体对象属性名
  --params.filter.conditionValue
    optional    string    body    查询条件值(已过时)
  --params.filter.conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --params.filter.conditions.[N]
    optional    array<string>    body    查询条件列表。
  --params.filter.ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --params.filter.joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --params.filter.joiner
    optional    string    body    是否忽略大小写，默认为否
  --params.filter.operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --params.filter.preCondition
    optional    string    body    当前condition对象的上一层级
  --params.isNeedTotal
    optional    boolean    body    是否需要查询总记录数
  --params.isPresentAll
    optional    boolean    body    是否需要展示所有参考对象信息
  --params.needPresentDetail.[N]
    optional    array<string>    body    需要展示详细信息的参考对象
  --params.nodeId
    optional    integer    body    分类节点id
  --params.orderBy
    optional    string    body    排序字段
  --params.orderByTableAlias
    optional    string    body    排序字段的表别名
  --params.publicData
    optional    string    body    多租查询参数
  --params.sort
    optional    string    body    排序方向
  --params.sorts.[N].orderBy
    optional    string    body    排序字段
  --params.sorts.[N].sort
    optional    string    body    排序方式（asc/desc）
  --params.sorts.[N].sortInfo
    optional    string    body    排序信息。
  --params.sorts.[N].sortInfoOrderBy
    optional    string    body    排序信息字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT ShowAttributesInfosClassificationNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ShowAttributesInfosClassificationNode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "conditions": [
        {
          "conditionName": "string",
          "conditionValue": "string",
          "conditionValues": [
            {}
          ],
          "conditions": [
            {}
          ],
          "ignoreStr": true,
          "joinTableAlias": "string",
          "joiner": "string",
          "operator": "string",
          "preCondition": "string"
        }
      ],
      "decrypt": true,
      "entityType": "string",
      "filter": {
        "conditionName": "string",
        "conditionValue": "string",
        "conditionValues": [
          {}
        ],
        "conditions": [
          {}
        ],
        "ignoreStr": true,
        "joinTableAlias": "string",
        "joiner": "string",
        "operator": "string",
        "preCondition": "string"
      },
      "isNeedTotal": true,
      "isPresentAll": true,
      "needPresentDetail": [
        {}
      ],
      "nodeId": 0,
      "orderBy": "string",
      "orderByTableAlias": "string",
      "publicData": "EXCLUDE_PUBLIC_DATA",
      "sort": "string",
      "sorts": [
        {
          "orderBy": "string",
          "sort": "string",
          "sortInfo": "string",
          "sortInfoOrderBy": "string"
        }
      ]
    }
  },
  "path": {
    "appName": "value",
    "curPage": 1,
    "pageSize": 1
  },
  "query": {
    "endIndex": 1,
    "maxPageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ShowAttributesInfosClassificationNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].constraint.caseMode
    string    大小写约束：UPPER，小写约束，存数据库时小写；LOWER，大写约束，存数据库时大写；DEFAULT或null不处理
  [N].constraint.classification.classificationNumber
    string    分类节点编码
  [N].constraint.enumeration.defaultValue
    string    默认枚举值
  [N].constraint.enumeration.enumName
    string    枚举定义的英文名称
  [N].constraint.fileBlockSize
    integer    fileBlockSize
  [N].constraint.fileStorageType
    string    存储值方式
  [N].constraint.fileValidExtensions.[N]
    array<string>    fileValidExtensions
  [N].constraint.largeFileSizeUnit
    string    largeFileSizeUnit
  [N].constraint.largeFileUploadSize
    number    largeFileUploadSize
  [N].constraint.legalValueType
    string    合法值类型
  [N].constraint.length
    integer    长度约束
  [N].constraint.multiValue
    boolean    多值约束：true=允许,false=不允许
  [N].constraint.notnull
    boolean    非空约束 是否必填；true:必填，false:非必填
  [N].constraint.precision
    integer    精度约束(小数保留位数)
  [N].constraint.range
    string    范围约束
  [N].constraint.regular.regular
    string    正则表达式
  [N].constraint.secretLevel
    string    密级约束
  [N].constraint.stockInDB
    boolean    stockInDB
  [N].constraint.unit.unitId
    string    计量单位Id
  [N].constraint.unit.unitTypeId
    string    单位类型Id
  [N].constraint.variable
    boolean    可变约束：true=值可修改,false=值不可修改
  [N].description
    string    中文描述
  [N].descriptionEn
    string    英文描述
  [N].enable
    boolean    是否有效
  [N].enumDefaultValueNameEn
    string    枚举默认值英文名称
  [N].enumNameEn
    string    枚举类型英文名称
  [N].extendedInformation
    string    扩展信息
  [N].id
    integer    ID
  [N].linkId
    integer    系ID
  [N].measuringUnitId
    string    计量单位ID
  [N].name
    string    中文名称
  [N].nameEn
    string    英文名称
  [N].numberType
    string    编码类型
  [N].type
    string    类型
  [N].unitTypeId
    string    单位类型IO
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "constraint": {
      "caseMode": "DEFAULT",
      "classification": {
        "classificationNumber": "string"
      },
      "enumeration": {
        "defaultValue": "string",
        "enumName": "string"
      },
      "fileBlockSize": 0,
      "fileStorageType": "string",
      "fileValidExtensions": [
        "string"
      ],
      "largeFileSizeUnit": "string",
      "largeFileUploadSize": 0,
      "legalValueType": "string",
      "length": 0,
      "multiValue": true,
      "notnull": true,
      "precision": 0,
      "range": "string",
      "regular": {
        "regular": "string"
      },
      "secretLevel": "string",
      "stockInDB": true,
      "unit": {
        "unitId": "string",
        "unitTypeId": "string"
      },
      "variable": true
    },
    "description": "string",
    "descriptionEn": "string",
    "enable": true,
    "enumDefaultValueNameEn": "string",
    "enumNameEn": "string",
    "extendedInformation": "string",
    "id": 0,
    "linkId": 0,
    "measuringUnitId": "string",
    "name": "string",
    "nameEn": "string",
    "numberType": "string",
    "type": "string",
    "unitTypeId": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
