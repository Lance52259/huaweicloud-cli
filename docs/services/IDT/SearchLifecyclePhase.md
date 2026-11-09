# SearchLifecyclePhase

find

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecyclePhase/find`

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

执行 `hcloud IDT SearchLifecyclePhase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SearchLifecyclePhase --skeleton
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
hcloud IDT SearchLifecyclePhase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名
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
  [N].description
    string    描述
  [N].id
    integer    ID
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
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].order
    integer    顺序
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].securityLevel
    string    安全密级
  [N].state.businessCode
    string    编码
  [N].state.className
    string    类名
  [N].state.createTime.date
    integer    -
  [N].state.createTime.day
    integer    -
  [N].state.createTime.hours
    integer    -
  [N].state.createTime.minutes
    integer    -
  [N].state.createTime.month
    integer    -
  [N].state.createTime.nanos
    integer    -
  [N].state.createTime.seconds
    integer    -
  [N].state.createTime.time
    integer    -
  [N].state.createTime.timezoneOffset
    integer    -
  [N].state.createTime.year
    integer    -
  [N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.description
    string    中文描述
  [N].state.descriptionEn
    string    英文描述
  [N].state.disableFlag
    boolean    失效标识
  [N].state.extAttrMap
    object    -
  [N].state.extAttrs.[N].className
    string    类名
  [N].state.extAttrs.[N].createTime.date
    integer    -
  [N].state.extAttrs.[N].createTime.day
    integer    -
  [N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].state.extAttrs.[N].createTime.month
    integer    -
  [N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].state.extAttrs.[N].createTime.time
    integer    -
  [N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].createTime.year
    integer    -
  [N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].id
    integer    ID
  [N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].name
    string    名称
  [N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.extAttrs.[N].tenant.className
    string    类名
  [N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].state.extAttrs.[N].tenant.description
    string    描述
  [N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].tenant.name
    string    名称
  [N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].state.extAttrs.[N].type
    string    类型
  [N].state.extAttrs.[N].value
    object    值
  [N].state.id
    integer    ID
  [N].state.internalName
    string    内部名称
  [N].state.lastUpdateTime.date
    integer    -
  [N].state.lastUpdateTime.day
    integer    -
  [N].state.lastUpdateTime.hours
    integer    -
  [N].state.lastUpdateTime.minutes
    integer    -
  [N].state.lastUpdateTime.month
    integer    -
  [N].state.lastUpdateTime.nanos
    integer    -
  [N].state.lastUpdateTime.seconds
    integer    -
  [N].state.lastUpdateTime.time
    integer    -
  [N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].state.lastUpdateTime.year
    integer    -
  [N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.name
    string    中文名称
  [N].state.nameEn
    string    英文名称
  [N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].state.rdmExtensionType
    string    扩展类型
  [N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.tenant.className
    string    类名
  [N].state.tenant.code
    string    租户编码
  [N].state.tenant.createTime.date
    integer    -
  [N].state.tenant.createTime.day
    integer    -
  [N].state.tenant.createTime.hours
    integer    -
  [N].state.tenant.createTime.minutes
    integer    -
  [N].state.tenant.createTime.month
    integer    -
  [N].state.tenant.createTime.nanos
    integer    -
  [N].state.tenant.createTime.seconds
    integer    -
  [N].state.tenant.createTime.time
    integer    -
  [N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].state.tenant.createTime.year
    integer    -
  [N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].state.tenant.description
    string    描述
  [N].state.tenant.disableFlag
    boolean    失效标识
  [N].state.tenant.id
    integer    ID
  [N].state.tenant.kiaguid
    string    KIA密级
  [N].state.tenant.lastUpdateTime.date
    integer    -
  [N].state.tenant.lastUpdateTime.day
    integer    -
  [N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].state.tenant.lastUpdateTime.month
    integer    -
  [N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].state.tenant.lastUpdateTime.time
    integer    -
  [N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].state.tenant.lastUpdateTime.year
    integer    -
  [N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.tenant.name
    string    名称
  [N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.tenant.securityLevel
    string    安全密级
  [N].stateMachine.[N]
    array<object>    状态机
  [N].template.clazz
    string    类名称
  [N].template.id
    integer    ID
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
    "order": 0,
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "securityLevel": "string",
    "state": {
      "businessCode": "string",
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
      "description": "string",
      "descriptionEn": "string",
      "disableFlag": false,
      "extAttrMap": {},
      "extAttrs": [
        {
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
          "name": "string",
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
          },
          "type": "string",
          "value": {}
        }
      ],
      "id": 0,
      "internalName": "string",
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
      "nameEn": "string",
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
    },
    "stateMachine": [
      {}
    ],
    "template": {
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
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
