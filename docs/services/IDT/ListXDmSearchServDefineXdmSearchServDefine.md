# ListXDmSearchServDefineXdmSearchServDefine

list

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServDefine/list`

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

执行 `hcloud IDT ListXDmSearchServDefineXdmSearchServDefine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListXDmSearchServDefineXdmSearchServDefine --skeleton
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
hcloud IDT ListXDmSearchServDefineXdmSearchServDefine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].branch.className
    string    类名称
  [N].branch.createTime.date
    integer    -
  [N].branch.createTime.day
    integer    -
  [N].branch.createTime.hours
    integer    -
  [N].branch.createTime.minutes
    integer    -
  [N].branch.createTime.month
    integer    -
  [N].branch.createTime.nanos
    integer    -
  [N].branch.createTime.seconds
    integer    -
  [N].branch.createTime.time
    integer    -
  [N].branch.createTime.timezoneOffset
    integer    -
  [N].branch.createTime.year
    integer    -
  [N].branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].branch.id
    integer    ID
  [N].branch.lastUpdateTime.date
    integer    -
  [N].branch.lastUpdateTime.day
    integer    -
  [N].branch.lastUpdateTime.hours
    integer    -
  [N].branch.lastUpdateTime.minutes
    integer    -
  [N].branch.lastUpdateTime.month
    integer    -
  [N].branch.lastUpdateTime.nanos
    integer    -
  [N].branch.lastUpdateTime.seconds
    integer    -
  [N].branch.lastUpdateTime.time
    integer    -
  [N].branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].branch.lastUpdateTime.year
    integer    -
  [N].branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].branch.rdmDeleteFlag
    integer    删除标志
  [N].branch.rdmExtensionType
    string    扩展类型
  [N].branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].branch.tenant.clazz
    string    类名称
  [N].branch.tenant.id
    integer    ID
  [N].branch.version
    string    大版本号
  [N].checkOutTime.date
    integer    -
  [N].checkOutTime.day
    integer    -
  [N].checkOutTime.hours
    integer    -
  [N].checkOutTime.minutes
    integer    -
  [N].checkOutTime.month
    integer    -
  [N].checkOutTime.nanos
    integer    -
  [N].checkOutTime.seconds
    integer    -
  [N].checkOutTime.time
    integer    -
  [N].checkOutTime.timezoneOffset
    integer    -
  [N].checkOutTime.year
    integer    -
  [N].checkOutUserName
    string    检出人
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
  [N].description
    string    描述
  [N].descriptionEn
    string    英文描述
  [N].disableFlag
    boolean    失效标识
  [N].dmentityVersion
    string    对应typedefinition中的entityversion
  [N].dmentityVersionName
    string    实体名称
  [N].esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  [N].graphId
    string    关联图id
  [N].id
    integer    ID
  [N].iteration
    integer    迭代版本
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
  [N].latest
    boolean    最新实体
  [N].latestIteration
    boolean    最新迭代版本
  [N].latestVersion
    boolean    最新版本
  [N].lifecycleState.clazz
    string    类名称
  [N].lifecycleState.id
    integer    ID
  [N].lifecycleTemplate.clazz
    string    类名称
  [N].lifecycleTemplate.id
    integer    ID
  [N].master.className
    string    类名称
  [N].master.createTime.date
    integer    -
  [N].master.createTime.day
    integer    -
  [N].master.createTime.hours
    integer    -
  [N].master.createTime.minutes
    integer    -
  [N].master.createTime.month
    integer    -
  [N].master.createTime.nanos
    integer    -
  [N].master.createTime.seconds
    integer    -
  [N].master.createTime.time
    integer    -
  [N].master.createTime.timezoneOffset
    integer    -
  [N].master.createTime.year
    integer    -
  [N].master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].master.id
    integer    ID
  [N].master.lastUpdateTime.date
    integer    -
  [N].master.lastUpdateTime.day
    integer    -
  [N].master.lastUpdateTime.hours
    integer    -
  [N].master.lastUpdateTime.minutes
    integer    -
  [N].master.lastUpdateTime.month
    integer    -
  [N].master.lastUpdateTime.nanos
    integer    -
  [N].master.lastUpdateTime.seconds
    integer    -
  [N].master.lastUpdateTime.time
    integer    -
  [N].master.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.lastUpdateTime.year
    integer    -
  [N].master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].master.rdmDeleteFlag
    integer    删除标志
  [N].master.rdmExtensionType
    string    扩展类型
  [N].master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tenant.clazz
    string    类名称
  [N].master.tenant.id
    integer    ID
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].needRefresh
    boolean    是否需要更新
  [N].owner
    string    服务拥有者
  [N].rdmDeleteFlag
    integer    删除标志
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].securityLevel
    string    安全密级
  [N].step
    integer    链路的第几步
  [N].tenant.clazz
    string    类名称
  [N].tenant.id
    integer    ID
  [N].version
    string    版本号
  [N].versionCode
    integer    业务版本内码
  [N].workingCopy
    boolean    是否已检出
  [N].workingState.alias
    string    -
  [N].workingState.cnName
    string    中文名称
  [N].workingState.code
    string    编码
  [N].workingState.enName
    string    英文名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "branch": {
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
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "tenant": {
        "clazz": "string",
        "id": 0
      },
      "version": "string"
    },
    "checkOutTime": {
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
    "checkOutUserName": "string",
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
    "dmentityVersion": "string",
    "dmentityVersionName": "string",
    "esindexId": "string",
    "graphId": "string",
    "id": 0,
    "iteration": 0,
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
    "latest": true,
    "latestIteration": true,
    "latestVersion": true,
    "lifecycleState": {
      "clazz": "string",
      "id": 0
    },
    "lifecycleTemplate": {
      "clazz": "string",
      "id": 0
    },
    "master": {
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
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "tenant": {
        "clazz": "string",
        "id": 0
      }
    },
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "needRefresh": false,
    "owner": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "securityLevel": "string",
    "step": 0,
    "tenant": {
      "clazz": "string",
      "id": 0
    },
    "version": "string",
    "versionCode": 0,
    "workingCopy": true,
    "workingState": {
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
