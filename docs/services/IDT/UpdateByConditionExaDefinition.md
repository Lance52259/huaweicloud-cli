# UpdateByConditionExaDefinition

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/EXADefinition/updateByCondition`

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
  --params.condition.conditions.[N].conditionName
    optional    string    body    条件名-实体对象属性名
  --params.condition.conditions.[N].conditionValue
    optional    string    body    查询条件值(已过时)
  --params.condition.conditions.[N].conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --params.condition.conditions.[N].conditions.[N]
    optional    array<string>    body    查询条件列表。
  --params.condition.conditions.[N].ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --params.condition.conditions.[N].joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --params.condition.conditions.[N].joiner
    optional    string    body    是否忽略大小写，默认为否
  --params.condition.conditions.[N].operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --params.condition.conditions.[N].preCondition
    optional    string    body    当前condition对象的上一层级
  --params.condition.decrypt
    optional    boolean    body    是否加密
  --params.condition.entityType
    optional    string    body    实体类型
  --params.condition.filter.conditionName
    optional    string    body    条件名-实体对象属性名
  --params.condition.filter.conditionValue
    optional    string    body    查询条件值(已过时)
  --params.condition.filter.conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --params.condition.filter.conditions.[N]
    optional    array<string>    body    查询条件列表。
  --params.condition.filter.ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --params.condition.filter.joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --params.condition.filter.joiner
    optional    string    body    是否忽略大小写，默认为否
  --params.condition.filter.operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --params.condition.filter.preCondition
    optional    string    body    当前condition对象的上一层级
  --params.condition.isNeedTotal
    optional    boolean    body    是否需要查询总记录数
  --params.condition.isPresentAll
    optional    boolean    body    是否需要展示所有参考对象信息
  --params.condition.needPresentDetail.[N]
    optional    array<string>    body    需要展示详细信息的参考对象
  --params.condition.orderBy
    optional    string    body    排序字段
  --params.condition.orderByTableAlias
    optional    string    body    排序字段的表别名
  --params.condition.publicData
    optional    string    body    多租查询参数
  --params.condition.sort
    optional    string    body    排序方向
  --params.condition.sorts.[N].orderBy
    optional    string    body    排序字段
  --params.condition.sorts.[N].sort
    optional    string    body    排序方式（asc/desc）
  --params.condition.sorts.[N].sortInfo
    optional    string    body    排序信息。
  --params.condition.sorts.[N].sortInfoOrderBy
    optional    string    body    排序信息字段。
  --params.updateDTO.category
    optional    string    body    属性分类
  --params.updateDTO.compose
    optional    boolean    body    是否组合关系
  --params.updateDTO.constraint
    optional    string    body    属性约束集
  --params.updateDTO.createTime.date
    optional    integer    body    -
  --params.updateDTO.createTime.hours
    optional    integer    body    -
  --params.updateDTO.createTime.minutes
    optional    integer    body    -
  --params.updateDTO.createTime.month
    optional    integer    body    -
  --params.updateDTO.createTime.nanos
    optional    integer    body    -
  --params.updateDTO.createTime.seconds
    optional    integer    body    -
  --params.updateDTO.createTime.time
    optional    integer    body    -
  --params.updateDTO.createTime.year
    optional    integer    body    -
  --params.updateDTO.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.description
    optional    string    body    描述
  --params.updateDTO.descriptionEn
    optional    string    body    英文描述
  --params.updateDTO.disableFlag
    optional    boolean    body    失效标识
  --params.updateDTO.enumDefaultValueNameEn
    optional    string    body    枚举默认值的英文名称
  --params.updateDTO.enumNameEn
    optional    string    body    枚举类型的英文名称
  --params.updateDTO.extendedInformation
    optional    string    body    扩展信息
  --params.updateDTO.id
    optional    integer    body    ID
  --params.updateDTO.kiaguid
    optional    string    body    关键信息资产ID
  --params.updateDTO.lastUpdateTime.date
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.hours
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.minutes
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.month
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.nanos
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.seconds
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.time
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.year
    optional    integer    body    -
  --params.updateDTO.measuringUnit.clazz
    optional    string    body    类名称
  --params.updateDTO.measuringUnit.id
    optional    integer    body    ID
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.name
    optional    string    body    名称
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.referenceId
    optional    integer    body    参考对象ID
  --params.updateDTO.referenceNameEn
    optional    string    body    参考对象英文名
  --params.updateDTO.referenceType
    optional    string    body    参考对象类型
  --params.updateDTO.securityLevel
    optional    string    body    安全级别
  --params.updateDTO.type
    optional    string    body    属性类型
  --params.updateDTO.unitType.clazz
    optional    string    body    类名称
  --params.updateDTO.unitType.id
    optional    integer    body    ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionExaDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionExaDefinition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "condition": {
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
      },
      "updateDTO": {
        "category": "string",
        "compose": true,
        "constraint": "string",
        "createTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "creator": "string",
        "description": "string",
        "descriptionEn": "string",
        "disableFlag": false,
        "enumDefaultValueNameEn": "string",
        "enumNameEn": "string",
        "extendedInformation": "string",
        "id": 0,
        "kiaguid": "string",
        "lastUpdateTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "measuringUnit": {
          "clazz": "string",
          "id": 0
        },
        "modifier": "string",
        "name": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "referenceId": 0,
        "referenceNameEn": "string",
        "referenceType": "string",
        "securityLevel": "string",
        "type": "string",
        "unitType": {
          "clazz": "string",
          "id": 0
        }
      }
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
hcloud IDT UpdateByConditionExaDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    编码
  [N].category
    string    属性分类
  [N].className
    string    类名
  [N].compose
    boolean    是否组合关系
  [N].constraint
    string    属性约束集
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
  [N].descriptionEn
    string    英文描述
  [N].disableFlag
    boolean    失效标识
  [N].enumDefaultValueNameEn
    string    枚举默认值的英文名称
  [N].enumNameEn
    string    枚举类型的英文名称
  [N].extendedInformation
    string    扩展信息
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
  [N].measuringUnit.basicUnit
    boolean    基本单位
  [N].measuringUnit.businessCode
    string    业务编码
  [N].measuringUnit.className
    string    类名
  [N].measuringUnit.conversionRate
    string    换算率
  [N].measuringUnit.createTime.date
    integer    -
  [N].measuringUnit.createTime.day
    integer    -
  [N].measuringUnit.createTime.hours
    integer    -
  [N].measuringUnit.createTime.minutes
    integer    -
  [N].measuringUnit.createTime.month
    integer    -
  [N].measuringUnit.createTime.nanos
    integer    -
  [N].measuringUnit.createTime.seconds
    integer    -
  [N].measuringUnit.createTime.time
    integer    -
  [N].measuringUnit.createTime.timezoneOffset
    integer    -
  [N].measuringUnit.createTime.year
    integer    -
  [N].measuringUnit.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.descriptionCn
    string    中文描述
  [N].measuringUnit.descriptionEn
    string    英文描述
  [N].measuringUnit.disableFlag
    boolean    失效标识
  [N].measuringUnit.disabledTime.date
    integer    -
  [N].measuringUnit.disabledTime.day
    integer    -
  [N].measuringUnit.disabledTime.hours
    integer    -
  [N].measuringUnit.disabledTime.minutes
    integer    -
  [N].measuringUnit.disabledTime.month
    integer    -
  [N].measuringUnit.disabledTime.nanos
    integer    -
  [N].measuringUnit.disabledTime.seconds
    integer    -
  [N].measuringUnit.disabledTime.time
    integer    -
  [N].measuringUnit.disabledTime.timezoneOffset
    integer    -
  [N].measuringUnit.disabledTime.year
    integer    -
  [N].measuringUnit.enabledTime.date
    integer    -
  [N].measuringUnit.enabledTime.day
    integer    -
  [N].measuringUnit.enabledTime.hours
    integer    -
  [N].measuringUnit.enabledTime.minutes
    integer    -
  [N].measuringUnit.enabledTime.month
    integer    -
  [N].measuringUnit.enabledTime.nanos
    integer    -
  [N].measuringUnit.enabledTime.seconds
    integer    -
  [N].measuringUnit.enabledTime.time
    integer    -
  [N].measuringUnit.enabledTime.timezoneOffset
    integer    -
  [N].measuringUnit.enabledTime.year
    integer    -
  [N].measuringUnit.expirationTime.date
    integer    -
  [N].measuringUnit.expirationTime.day
    integer    -
  [N].measuringUnit.expirationTime.hours
    integer    -
  [N].measuringUnit.expirationTime.minutes
    integer    -
  [N].measuringUnit.expirationTime.month
    integer    -
  [N].measuringUnit.expirationTime.nanos
    integer    -
  [N].measuringUnit.expirationTime.seconds
    integer    -
  [N].measuringUnit.expirationTime.time
    integer    -
  [N].measuringUnit.expirationTime.timezoneOffset
    integer    -
  [N].measuringUnit.expirationTime.year
    integer    -
  [N].measuringUnit.extAttrMap
    object    -
  [N].measuringUnit.extAttrs.[N].className
    string    类名
  [N].measuringUnit.extAttrs.[N].createTime.date
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.day
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.hours
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.minutes
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.month
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.nanos
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.seconds
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.time
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].measuringUnit.extAttrs.[N].createTime.year
    integer    -
  [N].measuringUnit.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.extAttrs.[N].id
    integer    ID
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnit.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].measuringUnit.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.extAttrs.[N].name
    string    名称
  [N].measuringUnit.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnit.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].measuringUnit.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnit.extAttrs.[N].tenant.className
    string    类名
  [N].measuringUnit.extAttrs.[N].tenant.code
    string    租户编码
  [N].measuringUnit.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].measuringUnit.extAttrs.[N].tenant.description
    string    描述
  [N].measuringUnit.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].measuringUnit.extAttrs.[N].tenant.id
    integer    ID
  [N].measuringUnit.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].measuringUnit.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.extAttrs.[N].tenant.name
    string    名称
  [N].measuringUnit.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnit.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnit.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnit.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].measuringUnit.extAttrs.[N].type
    string    类型
  [N].measuringUnit.extAttrs.[N].value
    object    值
  [N].measuringUnit.id
    integer    ID
  [N].measuringUnit.lastUpdateTime.date
    integer    -
  [N].measuringUnit.lastUpdateTime.day
    integer    -
  [N].measuringUnit.lastUpdateTime.hours
    integer    -
  [N].measuringUnit.lastUpdateTime.minutes
    integer    -
  [N].measuringUnit.lastUpdateTime.month
    integer    -
  [N].measuringUnit.lastUpdateTime.nanos
    integer    -
  [N].measuringUnit.lastUpdateTime.seconds
    integer    -
  [N].measuringUnit.lastUpdateTime.time
    integer    -
  [N].measuringUnit.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnit.lastUpdateTime.year
    integer    -
  [N].measuringUnit.measuringUnitCode
    string    计量单位编码
  [N].measuringUnit.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.name
    string    名称
  [N].measuringUnit.nameEn
    string    英文名称
  [N].measuringUnit.rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnit.rdmExtensionType
    string    扩展类型
  [N].measuringUnit.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnit.tenant.className
    string    类名
  [N].measuringUnit.tenant.code
    string    租户编码
  [N].measuringUnit.tenant.createTime.date
    integer    -
  [N].measuringUnit.tenant.createTime.day
    integer    -
  [N].measuringUnit.tenant.createTime.hours
    integer    -
  [N].measuringUnit.tenant.createTime.minutes
    integer    -
  [N].measuringUnit.tenant.createTime.month
    integer    -
  [N].measuringUnit.tenant.createTime.nanos
    integer    -
  [N].measuringUnit.tenant.createTime.seconds
    integer    -
  [N].measuringUnit.tenant.createTime.time
    integer    -
  [N].measuringUnit.tenant.createTime.timezoneOffset
    integer    -
  [N].measuringUnit.tenant.createTime.year
    integer    -
  [N].measuringUnit.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.tenant.dataSource
    string    租户使用的数据源名称
  [N].measuringUnit.tenant.description
    string    描述
  [N].measuringUnit.tenant.disableFlag
    boolean    失效标识
  [N].measuringUnit.tenant.id
    integer    ID
  [N].measuringUnit.tenant.kiaguid
    string    KIA密级
  [N].measuringUnit.tenant.lastUpdateTime.date
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.day
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.hours
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.minutes
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.month
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.nanos
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.seconds
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.time
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnit.tenant.lastUpdateTime.year
    integer    -
  [N].measuringUnit.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnit.tenant.name
    string    名称
  [N].measuringUnit.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnit.tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnit.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnit.tenant.securityLevel
    string    安全密级
  [N].measuringUnit.unitSymbol
    string    单位符号
  [N].measuringUnit.unitType.clazz
    string    类名称
  [N].measuringUnit.unitType.id
    integer    ID
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].referenceId
    integer    参考对象ID
  [N].referenceNameEn
    string    参考对象英文名
  [N].referenceType
    string    参考对象类型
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
  [N].type
    string    属性类型
  [N].unitType.businessCode
    string    业务编码
  [N].unitType.className
    string    类名
  [N].unitType.createTime.date
    integer    -
  [N].unitType.createTime.day
    integer    -
  [N].unitType.createTime.hours
    integer    -
  [N].unitType.createTime.minutes
    integer    -
  [N].unitType.createTime.month
    integer    -
  [N].unitType.createTime.nanos
    integer    -
  [N].unitType.createTime.seconds
    integer    -
  [N].unitType.createTime.time
    integer    -
  [N].unitType.createTime.timezoneOffset
    integer    -
  [N].unitType.createTime.year
    integer    -
  [N].unitType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.descriptionCn
    string    中文描述
  [N].unitType.descriptionEn
    string    英文描述
  [N].unitType.disableFlag
    boolean    失效标识
  [N].unitType.disabledTime.date
    integer    -
  [N].unitType.disabledTime.day
    integer    -
  [N].unitType.disabledTime.hours
    integer    -
  [N].unitType.disabledTime.minutes
    integer    -
  [N].unitType.disabledTime.month
    integer    -
  [N].unitType.disabledTime.nanos
    integer    -
  [N].unitType.disabledTime.seconds
    integer    -
  [N].unitType.disabledTime.time
    integer    -
  [N].unitType.disabledTime.timezoneOffset
    integer    -
  [N].unitType.disabledTime.year
    integer    -
  [N].unitType.enabledTime.date
    integer    -
  [N].unitType.enabledTime.day
    integer    -
  [N].unitType.enabledTime.hours
    integer    -
  [N].unitType.enabledTime.minutes
    integer    -
  [N].unitType.enabledTime.month
    integer    -
  [N].unitType.enabledTime.nanos
    integer    -
  [N].unitType.enabledTime.seconds
    integer    -
  [N].unitType.enabledTime.time
    integer    -
  [N].unitType.enabledTime.timezoneOffset
    integer    -
  [N].unitType.enabledTime.year
    integer    -
  [N].unitType.expirationTime.date
    integer    -
  [N].unitType.expirationTime.day
    integer    -
  [N].unitType.expirationTime.hours
    integer    -
  [N].unitType.expirationTime.minutes
    integer    -
  [N].unitType.expirationTime.month
    integer    -
  [N].unitType.expirationTime.nanos
    integer    -
  [N].unitType.expirationTime.seconds
    integer    -
  [N].unitType.expirationTime.time
    integer    -
  [N].unitType.expirationTime.timezoneOffset
    integer    -
  [N].unitType.expirationTime.year
    integer    -
  [N].unitType.extAttrMap
    object    -
  [N].unitType.extAttrs.[N].className
    string    类名
  [N].unitType.extAttrs.[N].createTime.date
    integer    -
  [N].unitType.extAttrs.[N].createTime.day
    integer    -
  [N].unitType.extAttrs.[N].createTime.hours
    integer    -
  [N].unitType.extAttrs.[N].createTime.minutes
    integer    -
  [N].unitType.extAttrs.[N].createTime.month
    integer    -
  [N].unitType.extAttrs.[N].createTime.nanos
    integer    -
  [N].unitType.extAttrs.[N].createTime.seconds
    integer    -
  [N].unitType.extAttrs.[N].createTime.time
    integer    -
  [N].unitType.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].unitType.extAttrs.[N].createTime.year
    integer    -
  [N].unitType.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.extAttrs.[N].id
    integer    ID
  [N].unitType.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].unitType.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.extAttrs.[N].name
    string    名称
  [N].unitType.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].unitType.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.extAttrs.[N].tenant.className
    string    类名
  [N].unitType.extAttrs.[N].tenant.code
    string    租户编码
  [N].unitType.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].unitType.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].unitType.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].unitType.extAttrs.[N].tenant.description
    string    描述
  [N].unitType.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].unitType.extAttrs.[N].tenant.id
    integer    ID
  [N].unitType.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].unitType.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.extAttrs.[N].tenant.name
    string    名称
  [N].unitType.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].unitType.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].unitType.extAttrs.[N].type
    string    类型
  [N].unitType.extAttrs.[N].value
    object    值
  [N].unitType.id
    integer    ID
  [N].unitType.lastUpdateTime.date
    integer    -
  [N].unitType.lastUpdateTime.day
    integer    -
  [N].unitType.lastUpdateTime.hours
    integer    -
  [N].unitType.lastUpdateTime.minutes
    integer    -
  [N].unitType.lastUpdateTime.month
    integer    -
  [N].unitType.lastUpdateTime.nanos
    integer    -
  [N].unitType.lastUpdateTime.seconds
    integer    -
  [N].unitType.lastUpdateTime.time
    integer    -
  [N].unitType.lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.lastUpdateTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].basicUnit
    boolean    基本单位
  [N].unitType.measuringUnitList.[N].businessCode
    string    业务编码
  [N].unitType.measuringUnitList.[N].className
    string    类名
  [N].unitType.measuringUnitList.[N].conversionRate
    string    换算率
  [N].unitType.measuringUnitList.[N].createTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].createTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].descriptionCn
    string    中文描述
  [N].unitType.measuringUnitList.[N].descriptionEn
    string    英文描述
  [N].unitType.measuringUnitList.[N].disableFlag
    boolean    失效标识
  [N].unitType.measuringUnitList.[N].disabledTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].disabledTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].enabledTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].expirationTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrMap
    object    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].className
    string    类名
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].extAttrs.[N].name
    string    名称
  [N].unitType.measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].unitType.measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].unitType.measuringUnitList.[N].extAttrs.[N].type
    string    类型
  [N].unitType.measuringUnitList.[N].extAttrs.[N].value
    object    值
  [N].unitType.measuringUnitList.[N].id
    integer    ID
  [N].unitType.measuringUnitList.[N].lastUpdateTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].lastUpdateTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  [N].unitType.measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].name
    string    名称
  [N].unitType.measuringUnitList.[N].nameEn
    string    英文名称
  [N].unitType.measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  [N].unitType.measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.measuringUnitList.[N].tenant.className
    string    类名
  [N].unitType.measuringUnitList.[N].tenant.code
    string    租户编码
  [N].unitType.measuringUnitList.[N].tenant.createTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.createTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].unitType.measuringUnitList.[N].tenant.description
    string    描述
  [N].unitType.measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  [N].unitType.measuringUnitList.[N].tenant.id
    integer    ID
  [N].unitType.measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].unitType.measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.measuringUnitList.[N].tenant.name
    string    名称
  [N].unitType.measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].unitType.measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  [N].unitType.measuringUnitList.[N].unitSymbol
    string    单位符号
  [N].unitType.measuringUnitList.[N].unitType.clazz
    string    类名称
  [N].unitType.measuringUnitList.[N].unitType.id
    integer    ID
  [N].unitType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.name
    string    名称
  [N].unitType.nameEn
    string    英文名称
  [N].unitType.rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.rdmExtensionType
    string    扩展类型
  [N].unitType.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.tenant.className
    string    类名
  [N].unitType.tenant.code
    string    租户编码
  [N].unitType.tenant.createTime.date
    integer    -
  [N].unitType.tenant.createTime.day
    integer    -
  [N].unitType.tenant.createTime.hours
    integer    -
  [N].unitType.tenant.createTime.minutes
    integer    -
  [N].unitType.tenant.createTime.month
    integer    -
  [N].unitType.tenant.createTime.nanos
    integer    -
  [N].unitType.tenant.createTime.seconds
    integer    -
  [N].unitType.tenant.createTime.time
    integer    -
  [N].unitType.tenant.createTime.timezoneOffset
    integer    -
  [N].unitType.tenant.createTime.year
    integer    -
  [N].unitType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.tenant.dataSource
    string    租户使用的数据源名称
  [N].unitType.tenant.description
    string    描述
  [N].unitType.tenant.disableFlag
    boolean    失效标识
  [N].unitType.tenant.id
    integer    ID
  [N].unitType.tenant.kiaguid
    string    KIA密级
  [N].unitType.tenant.lastUpdateTime.date
    integer    -
  [N].unitType.tenant.lastUpdateTime.day
    integer    -
  [N].unitType.tenant.lastUpdateTime.hours
    integer    -
  [N].unitType.tenant.lastUpdateTime.minutes
    integer    -
  [N].unitType.tenant.lastUpdateTime.month
    integer    -
  [N].unitType.tenant.lastUpdateTime.nanos
    integer    -
  [N].unitType.tenant.lastUpdateTime.seconds
    integer    -
  [N].unitType.tenant.lastUpdateTime.time
    integer    -
  [N].unitType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].unitType.tenant.lastUpdateTime.year
    integer    -
  [N].unitType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].unitType.tenant.name
    string    名称
  [N].unitType.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].unitType.tenant.rdmExtensionType
    string    扩展类型
  [N].unitType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].unitType.tenant.securityLevel
    string    安全密级
  [N].unitType.unitGbFlag
    boolean    是否国标单位
  [N].unitType.unitTypeCode
    string    单位分类编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "businessCode": "string",
    "category": "string",
    "className": "string",
    "compose": true,
    "constraint": "string",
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
    "enumDefaultValueNameEn": "string",
    "enumNameEn": "string",
    "extendedInformation": "string",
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
    "measuringUnit": {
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
      "disabledTime": {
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
      "enabledTime": {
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
      "expirationTime": {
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
      "unitSymbol": "string",
      "unitType": {
        "clazz": "string",
        "id": 0
      }
    },
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "referenceId": 0,
    "referenceNameEn": "string",
    "referenceType": "string",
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
    "type": "string",
    "unitType": {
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
      "disabledTime": {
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
      "enabledTime": {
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
      "expirationTime": {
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
          "disabledTime": {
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
          "enabledTime": {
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
          "expirationTime": {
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
      "unitGbFlag": true,
      "unitTypeCode": "string"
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
