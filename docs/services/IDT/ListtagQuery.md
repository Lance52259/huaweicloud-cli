# ListtagQuery

根据对象list属性查询对象且支持分页查询

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/tag/query`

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

执行 `hcloud IDT ListtagQuery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListtagQuery --skeleton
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
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ListtagQuery --cli-profile=profileName --cli-jsonInput=request.json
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
  [N].group.className
    string    类名
  [N].group.color.alias
    string    -
  [N].group.color.cnName
    string    -
  [N].group.color.code
    string    -
  [N].group.color.enName
    string    -
  [N].group.createTime.date
    integer    -
  [N].group.createTime.day
    integer    -
  [N].group.createTime.hours
    integer    -
  [N].group.createTime.minutes
    integer    -
  [N].group.createTime.month
    integer    -
  [N].group.createTime.nanos
    integer    -
  [N].group.createTime.seconds
    integer    -
  [N].group.createTime.time
    integer    -
  [N].group.createTime.timezoneOffset
    integer    -
  [N].group.createTime.year
    integer    -
  [N].group.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].group.description
    string    描述
  [N].group.fullPath
    string    用于存储当前节点全路径
  [N].group.id
    integer    ID
  [N].group.kiaguid
    string    KIA密级
  [N].group.lastUpdateTime.date
    integer    -
  [N].group.lastUpdateTime.day
    integer    -
  [N].group.lastUpdateTime.hours
    integer    -
  [N].group.lastUpdateTime.minutes
    integer    -
  [N].group.lastUpdateTime.month
    integer    -
  [N].group.lastUpdateTime.nanos
    integer    -
  [N].group.lastUpdateTime.seconds
    integer    -
  [N].group.lastUpdateTime.time
    integer    -
  [N].group.lastUpdateTime.timezoneOffset
    integer    -
  [N].group.lastUpdateTime.year
    integer    -
  [N].group.leafFlag
    boolean    是否叶子节点
  [N].group.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].group.name
    string    名称
  [N].group.nameCn
    string    中文名称
  [N].group.nameEn
    string    英文名称
  [N].group.parentNode.clazz
    string    类名称
  [N].group.parentNode.id
    integer    ID
  [N].group.rawFullPath
    string    用于存储当前节点原始全路径
  [N].group.rdmDeleteFlag
    integer    是否删除标识
  [N].group.rdmExtensionType
    string    扩展类型
  [N].group.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].group.rootNode.clazz
    string    类名称
  [N].group.rootNode.id
    integer    ID
  [N].group.securityLevel
    string    安全密级
  [N].group.tenant.className
    string    类名
  [N].group.tenant.code
    string    租户编码
  [N].group.tenant.createTime.date
    integer    -
  [N].group.tenant.createTime.day
    integer    -
  [N].group.tenant.createTime.hours
    integer    -
  [N].group.tenant.createTime.minutes
    integer    -
  [N].group.tenant.createTime.month
    integer    -
  [N].group.tenant.createTime.nanos
    integer    -
  [N].group.tenant.createTime.seconds
    integer    -
  [N].group.tenant.createTime.time
    integer    -
  [N].group.tenant.createTime.timezoneOffset
    integer    -
  [N].group.tenant.createTime.year
    integer    -
  [N].group.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].group.tenant.dataSource
    string    租户使用的数据源名称
  [N].group.tenant.description
    string    描述
  [N].group.tenant.disableFlag
    boolean    失效标识
  [N].group.tenant.id
    integer    ID
  [N].group.tenant.kiaguid
    string    KIA密级
  [N].group.tenant.lastUpdateTime.date
    integer    -
  [N].group.tenant.lastUpdateTime.day
    integer    -
  [N].group.tenant.lastUpdateTime.hours
    integer    -
  [N].group.tenant.lastUpdateTime.minutes
    integer    -
  [N].group.tenant.lastUpdateTime.month
    integer    -
  [N].group.tenant.lastUpdateTime.nanos
    integer    -
  [N].group.tenant.lastUpdateTime.seconds
    integer    -
  [N].group.tenant.lastUpdateTime.time
    integer    -
  [N].group.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].group.tenant.lastUpdateTime.year
    integer    -
  [N].group.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].group.tenant.name
    string    名称
  [N].group.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].group.tenant.rdmExtensionType
    string    扩展类型
  [N].group.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].group.tenant.securityLevel
    string    安全密级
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
  [N].nameCn
    string    中文名称
  [N].nameEn
    string    英文名称
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].securityLevel
    string    安全密级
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
  [N].type.alias
    string    -
  [N].type.cnName
    string    -
  [N].type.code
    string    -
  [N].type.enName
    string    -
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
    "group": {
      "className": "string",
      "color": {
        "alias": "string",
        "cnName": "string",
        "code": "string",
        "enName": "string"
      },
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
      "fullPath": "string",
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
      "leafFlag": true,
      "modifier": "string",
      "name": "string",
      "nameCn": "string",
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
      "securityLevel": "string",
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
    "nameCn": "string",
    "nameEn": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "securityLevel": "string",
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
    "type": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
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
