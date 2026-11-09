# ListUnitTypeQuery

根据对象入参查询对象列表属性且支持分页

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/UnitType/query/{{pageSize}}/{{curPage}}`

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

执行 `hcloud IDT ListUnitTypeQuery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListUnitTypeQuery --skeleton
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
hcloud IDT ListUnitTypeQuery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    业务编码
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].descriptionCn
    string    中文描述
  [N].descriptionEn
    string    英文描述
  [N].disableFlag
    boolean    失效标识
  [N].extAttrMap
    object    -
  [N].extAttrs.[N].className
    string    类名
  [N].extAttrs.[N].createTime.date
    integer    -
  [N].extAttrs.[N].createTime.day
    integer    -
  [N].extAttrs.[N].createTime.hours
    integer    -
  [N].extAttrs.[N].createTime.minutes
    integer    -
  [N].extAttrs.[N].createTime.month
    integer    -
  [N].extAttrs.[N].createTime.nanos
    integer    -
  [N].extAttrs.[N].createTime.seconds
    integer    -
  [N].extAttrs.[N].createTime.time
    integer    -
  [N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].createTime.year
    integer    -
  [N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].id
    integer    ID
  [N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].name
    string    名称
  [N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.className
    string    类名
  [N].extAttrs.[N].tenant.code
    string    租户编码
  [N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].extAttrs.[N].tenant.description
    string    描述
  [N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].extAttrs.[N].tenant.id
    integer    ID
  [N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.name
    string    名称
  [N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].extAttrs.[N].type
    string    类型
  [N].extAttrs.[N].value
    object    值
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
  [N].measuringUnitList.[N].basicUnit
    boolean    基本单位
  [N].measuringUnitList.[N].businessCode
    string    业务编码
  [N].measuringUnitList.[N].className
    string    类名称
  [N].measuringUnitList.[N].conversionRate
    string    换算率
  [N].measuringUnitList.[N].createTime.date
    integer    -
  [N].measuringUnitList.[N].createTime.day
    integer    -
  [N].measuringUnitList.[N].createTime.hours
    integer    -
  [N].measuringUnitList.[N].createTime.minutes
    integer    -
  [N].measuringUnitList.[N].createTime.month
    integer    -
  [N].measuringUnitList.[N].createTime.nanos
    integer    -
  [N].measuringUnitList.[N].createTime.seconds
    integer    -
  [N].measuringUnitList.[N].createTime.time
    integer    -
  [N].measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].createTime.year
    integer    -
  [N].measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].descriptionCn
    string    中文描述
  [N].measuringUnitList.[N].descriptionEn
    string    英文描述
  [N].measuringUnitList.[N].disableFlag
    boolean    失效标识
  [N].measuringUnitList.[N].extAttrMap
    object    -
  [N].measuringUnitList.[N].extAttrs.[N].className
    string    类名
  [N].measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].name
    string    名称
  [N].measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  [N].measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  [N].measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  [N].measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  [N].measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].measuringUnitList.[N].extAttrs.[N].type
    string    类型
  [N].measuringUnitList.[N].extAttrs.[N].value
    object    值
  [N].measuringUnitList.[N].id
    integer    ID
  [N].measuringUnitList.[N].lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  [N].measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].name
    string    名称
  [N].measuringUnitList.[N].nameEn
    string    英文名称
  [N].measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].tenant.className
    string    类名称
  [N].measuringUnitList.[N].tenant.code
    string    租户编码
  [N].measuringUnitList.[N].tenant.createTime.date
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.day
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.hours
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.month
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.time
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.year
    integer    -
  [N].measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].measuringUnitList.[N].tenant.description
    string    描述
  [N].measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  [N].measuringUnitList.[N].tenant.id
    integer    ID
  [N].measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].tenant.name
    string    名称
  [N].measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].unitSymbol
    string    单位符号
  [N].measuringUnitList.[N].unitType.clazz
    string    类名称
  [N].measuringUnitList.[N].unitType.id
    integer    ID
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].rdmExtensionType
    string    扩展类型
  [N].tenant.className
    string    类名称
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
  [N].tenant.rdmExtensionType
    string    扩展类型
  [N].unitGbFlag
    boolean    是否国标单位
  [N].unitTypeCode
    string    单位分类编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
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
    "descriptionCn": "string",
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
    "measuringUnitList": [
      {
        "basicUnit": true,
        "businessCode": "string",
        "className": "string",
        "conversionRate": "string",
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
        "descriptionCn": "string",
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
        "measuringUnitCode": "string",
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "rdmExtensionType": "string",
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
          "rdmExtensionType": "string",
          "tenant": null
        },
        "unitSymbol": "string",
        "unitType": {
          "clazz": "string",
          "id": 0
        }
      }
    ],
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "rdmExtensionType": "string",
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
      "rdmExtensionType": "string",
      "tenant": null
    },
    "unitGbFlag": true,
    "unitTypeCode": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
