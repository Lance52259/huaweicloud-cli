# ListXDmSearchColumnEntityXdmSearchColumnEntity

list

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchColumnEntity/list`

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
    optional    integer    query    当前页
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --pageSize
    optional    integer    query    每页大小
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

执行 `hcloud IDT ListXDmSearchColumnEntityXdmSearchColumnEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListXDmSearchColumnEntityXdmSearchColumnEntity --skeleton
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
    "appName": "value"
  },
  "query": {
    "curPage": 1,
    "endIndex": 1,
    "maxPageSize": 1,
    "pageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ListXDmSearchColumnEntityXdmSearchColumnEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].attrDesc
    string    字段属性描述
  [N].attrName
    string    模型属性名称
  [N].attrType.alias
    string    -
  [N].attrType.cnName
    string    -
  [N].attrType.code
    string    -
  [N].attrType.enName
    string    -
  [N].className
    string    类名称
  [N].createTime.date
    integer    -
  [N].createTime.day
    integer    -
  [N].createTime.hours
    integer    -
  [N].createTime.minutes
    integer    -
  [N].createTime.month
    integer    -
  [N].createTime.nanos
    integer    -
  [N].createTime.seconds
    integer    -
  [N].createTime.time
    integer    -
  [N].createTime.timezoneOffset
    integer    -
  [N].createTime.year
    integer    -
  [N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].datamodelVersionId
    string    数据模型版本id
  [N].description
    string    描述
  [N].displayUsage
    boolean    是否用于展示
  [N].dmVersionName
    string    数据模型/关系实体名称
  [N].holderType.alias
    string    -
  [N].holderType.cnName
    string    -
  [N].holderType.code
    string    -
  [N].holderType.enName
    string    -
  [N].id
    integer    ID
  [N].indexName
    string    索引字段名称
  [N].indexType.alias
    string    -
  [N].indexType.cnName
    string    -
  [N].indexType.code
    string    -
  [N].indexType.enName
    string    -
  [N].isExtendAttr
    boolean    是否扩展属性
  [N].kiaguid
    string    KIA密级
  [N].lastUpdateTime.date
    integer    -
  [N].lastUpdateTime.day
    integer    -
  [N].lastUpdateTime.hours
    integer    -
  [N].lastUpdateTime.minutes
    integer    -
  [N].lastUpdateTime.month
    integer    -
  [N].lastUpdateTime.nanos
    integer    -
  [N].lastUpdateTime.seconds
    integer    -
  [N].lastUpdateTime.time
    integer    -
  [N].lastUpdateTime.timezoneOffset
    integer    -
  [N].lastUpdateTime.year
    integer    -
  [N].matchType.alias
    string    -
  [N].matchType.cnName
    string    -
  [N].matchType.code
    string    -
  [N].matchType.enName
    string    -
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].name
    string    名称
  [N].rdmDeleteFlag
    integer    删除标志
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.clazz
    string    类名称
  [N].searchServDefineVersion.id
    integer    ID
  [N].searchUsage
    boolean    是否用于搜索
  [N].securityLevel
    string    安全密级
  [N].segMothod.[N].alias
    string    -
  [N].segMothod.[N].cnName
    string    -
  [N].segMothod.[N].code
    string    -
  [N].segMothod.[N].enName
    string    -
  [N].segOption.alias
    string    -
  [N].segOption.cnName
    string    -
  [N].segOption.code
    string    -
  [N].segOption.enName
    string    -
  [N].tenant.clazz
    string    类名称
  [N].tenant.id
    integer    ID
  [N].treeId
    string    祖先节点到当前节点的链路标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "attrDesc": "string",
    "attrName": "string",
    "attrType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "className": "string",
    "createTime": {
      "date": 0,
      "day": 0,
      "hours": 0,
      "minutes": 0,
      "month": 0,
      "nanos": 0,
      "seconds": 0,
      "time": 0,
      "timezoneOffset": 0,
      "year": 0
    },
    "creator": "string",
    "datamodelVersionId": "string",
    "description": "string",
    "displayUsage": false,
    "dmVersionName": "string",
    "holderType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "id": 0,
    "indexName": "string",
    "indexType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "isExtendAttr": false,
    "kiaguid": "string",
    "lastUpdateTime": {
      "date": 0,
      "day": 0,
      "hours": 0,
      "minutes": 0,
      "month": 0,
      "nanos": 0,
      "seconds": 0,
      "time": 0,
      "timezoneOffset": 0,
      "year": 0
    },
    "matchType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "modifier": "string",
    "name": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "searchServDefineVersion": {
      "clazz": "string",
      "id": 0
    },
    "searchUsage": false,
    "securityLevel": "string",
    "segMothod": [
      {
        "alias": "string",
        "cnName": "string",
        "code": "string",
        "enName": "string"
      }
    ],
    "segOption": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "tenant": {
      "clazz": "string",
      "id": 0
    },
    "treeId": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
