# SearchXdmPolicy

find

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPolicy/find`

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

执行 `hcloud IDT SearchXdmPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SearchXdmPolicy --skeleton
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
hcloud IDT SearchXdmPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名
  [N].controlledObjectId
    integer    受控对象id
  [N].controlledObjectName
    string    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  [N].controlledObjectType
    string    受控对象类型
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].dataEntityId
    integer    数据实体id
  [N].id
    integer    ID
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
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].negtive
    boolean    是否黑名单
  [N].policySet.className
    string    类名
  [N].policySet.code
    string    编码
  [N].policySet.createTime.date
    integer    -
  [N].policySet.createTime.day
    integer    -
  [N].policySet.createTime.hours
    integer    -
  [N].policySet.createTime.minutes
    integer    -
  [N].policySet.createTime.month
    integer    -
  [N].policySet.createTime.nanos
    integer    -
  [N].policySet.createTime.seconds
    integer    -
  [N].policySet.createTime.time
    integer    -
  [N].policySet.createTime.timezoneOffset
    integer    -
  [N].policySet.createTime.year
    integer    -
  [N].policySet.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.description
    string    中文描述
  [N].policySet.descriptionEn
    string    英文描述
  [N].policySet.fullPath
    string    用于存储当前节点全路径
  [N].policySet.id
    integer    ID
  [N].policySet.lastUpdateTime.date
    integer    -
  [N].policySet.lastUpdateTime.day
    integer    -
  [N].policySet.lastUpdateTime.hours
    integer    -
  [N].policySet.lastUpdateTime.minutes
    integer    -
  [N].policySet.lastUpdateTime.month
    integer    -
  [N].policySet.lastUpdateTime.nanos
    integer    -
  [N].policySet.lastUpdateTime.seconds
    integer    -
  [N].policySet.lastUpdateTime.time
    integer    -
  [N].policySet.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.lastUpdateTime.year
    integer    -
  [N].policySet.leafFlag
    boolean    是否叶子节点
  [N].policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.name
    string    中文名称
  [N].policySet.nameEn
    string    英文名称
  [N].policySet.parentNode.clazz
    string    类名称
  [N].policySet.parentNode.id
    integer    ID
  [N].policySet.rawFullPath
    string    用于存储当前节点原始全路径
  [N].policySet.rdmDeleteFlag
    integer    是否删除标识
  [N].policySet.rdmExtensionType
    string    扩展类型
  [N].policySet.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policySet.rootNode.clazz
    string    类名称
  [N].policySet.rootNode.id
    integer    ID
  [N].policySet.tenant.className
    string    类名
  [N].policySet.tenant.code
    string    租户编码
  [N].policySet.tenant.createTime.date
    integer    -
  [N].policySet.tenant.createTime.day
    integer    -
  [N].policySet.tenant.createTime.hours
    integer    -
  [N].policySet.tenant.createTime.minutes
    integer    -
  [N].policySet.tenant.createTime.month
    integer    -
  [N].policySet.tenant.createTime.nanos
    integer    -
  [N].policySet.tenant.createTime.seconds
    integer    -
  [N].policySet.tenant.createTime.time
    integer    -
  [N].policySet.tenant.createTime.timezoneOffset
    integer    -
  [N].policySet.tenant.createTime.year
    integer    -
  [N].policySet.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.tenant.dataSource
    string    租户使用的数据源名称
  [N].policySet.tenant.description
    string    描述
  [N].policySet.tenant.disableFlag
    boolean    失效标识
  [N].policySet.tenant.id
    integer    ID
  [N].policySet.tenant.kiaguid
    string    KIA密级
  [N].policySet.tenant.lastUpdateTime.date
    integer    -
  [N].policySet.tenant.lastUpdateTime.day
    integer    -
  [N].policySet.tenant.lastUpdateTime.hours
    integer    -
  [N].policySet.tenant.lastUpdateTime.minutes
    integer    -
  [N].policySet.tenant.lastUpdateTime.month
    integer    -
  [N].policySet.tenant.lastUpdateTime.nanos
    integer    -
  [N].policySet.tenant.lastUpdateTime.seconds
    integer    -
  [N].policySet.tenant.lastUpdateTime.time
    integer    -
  [N].policySet.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.tenant.lastUpdateTime.year
    integer    -
  [N].policySet.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.tenant.name
    string    名称
  [N].policySet.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].policySet.tenant.rdmExtensionType
    string    扩展类型
  [N].policySet.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policySet.tenant.securityLevel
    string    安全密级
  [N].principal.clazz
    string    类名称
  [N].principal.id
    integer    ID
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].tenant.className
    string    类名
  [N].tenant.code
    string    租户编码
  [N].tenant.createTime.date
    integer    -
  [N].tenant.createTime.day
    integer    -
  [N].tenant.createTime.hours
    integer    -
  [N].tenant.createTime.minutes
    integer    -
  [N].tenant.createTime.month
    integer    -
  [N].tenant.createTime.nanos
    integer    -
  [N].tenant.createTime.seconds
    integer    -
  [N].tenant.createTime.time
    integer    -
  [N].tenant.createTime.timezoneOffset
    integer    -
  [N].tenant.createTime.year
    integer    -
  [N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].tenant.dataSource
    string    租户使用的数据源名称
  [N].tenant.description
    string    描述
  [N].tenant.disableFlag
    boolean    失效标识
  [N].tenant.id
    integer    ID
  [N].tenant.kiaguid
    string    KIA密级
  [N].tenant.lastUpdateTime.date
    integer    -
  [N].tenant.lastUpdateTime.day
    integer    -
  [N].tenant.lastUpdateTime.hours
    integer    -
  [N].tenant.lastUpdateTime.minutes
    integer    -
  [N].tenant.lastUpdateTime.month
    integer    -
  [N].tenant.lastUpdateTime.nanos
    integer    -
  [N].tenant.lastUpdateTime.seconds
    integer    -
  [N].tenant.lastUpdateTime.time
    integer    -
  [N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].tenant.lastUpdateTime.year
    integer    -
  [N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].tenant.name
    string    名称
  [N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].tenant.rdmExtensionType
    string    扩展类型
  [N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].tenant.securityLevel
    string    安全密级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "className": "string",
    "controlledObjectId": 0,
    "controlledObjectName": "string",
    "controlledObjectType": "string",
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
    "dataEntityId": 0,
    "id": 0,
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
    "modifier": "string",
    "negtive": true,
    "policySet": {
      "className": "string",
      "code": "string",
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
      "description": "string",
      "descriptionEn": "string",
      "fullPath": "string",
      "id": 0,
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
      "leafFlag": true,
      "modifier": "string",
      "name": "string",
      "nameEn": "string",
      "parentNode": {
        "clazz": "string",
        "id": 0
      },
      "rawFullPath": "string",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "rootNode": {
        "clazz": "string",
        "id": 0
      },
      "tenant": {
        "className": "string",
        "code": "string",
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
        "dataSource": "DefaultDataSource",
        "description": "string",
        "disableFlag": false,
        "id": 0,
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
        "modifier": "string",
        "name": "string",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "string",
        "rdmVersion": 0,
        "securityLevel": "string",
        "tenant": null
      }
    },
    "principal": {
      "clazz": "string",
      "id": 0
    },
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "tenant": {
      "className": "string",
      "code": "string",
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
      "dataSource": "DefaultDataSource",
      "description": "string",
      "disableFlag": false,
      "id": 0,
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
      "modifier": "string",
      "name": "string",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "securityLevel": "string",
      "tenant": null
    }
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
