# UpdateByConditionUnitType

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/UnitType/updateByCondition`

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
  --params.updateDTO.descriptionCn
    optional    string    body    中文描述
  --params.updateDTO.descriptionEn
    optional    string    body    英文描述
  --params.updateDTO.disableFlag
    optional    boolean    body    失效标识
  --params.updateDTO.disabledTime.date
    optional    integer    body    -
  --params.updateDTO.disabledTime.hours
    optional    integer    body    -
  --params.updateDTO.disabledTime.minutes
    optional    integer    body    -
  --params.updateDTO.disabledTime.month
    optional    integer    body    -
  --params.updateDTO.disabledTime.nanos
    optional    integer    body    -
  --params.updateDTO.disabledTime.seconds
    optional    integer    body    -
  --params.updateDTO.disabledTime.time
    optional    integer    body    -
  --params.updateDTO.disabledTime.year
    optional    integer    body    -
  --params.updateDTO.enabledTime.date
    optional    integer    body    -
  --params.updateDTO.enabledTime.hours
    optional    integer    body    -
  --params.updateDTO.enabledTime.minutes
    optional    integer    body    -
  --params.updateDTO.enabledTime.month
    optional    integer    body    -
  --params.updateDTO.enabledTime.nanos
    optional    integer    body    -
  --params.updateDTO.enabledTime.seconds
    optional    integer    body    -
  --params.updateDTO.enabledTime.time
    optional    integer    body    -
  --params.updateDTO.enabledTime.year
    optional    integer    body    -
  --params.updateDTO.expirationTime.date
    optional    integer    body    -
  --params.updateDTO.expirationTime.hours
    optional    integer    body    -
  --params.updateDTO.expirationTime.minutes
    optional    integer    body    -
  --params.updateDTO.expirationTime.month
    optional    integer    body    -
  --params.updateDTO.expirationTime.nanos
    optional    integer    body    -
  --params.updateDTO.expirationTime.seconds
    optional    integer    body    -
  --params.updateDTO.expirationTime.time
    optional    integer    body    -
  --params.updateDTO.expirationTime.year
    optional    integer    body    -
  --params.updateDTO.extAttrMap
    optional    object    body    -
  --params.updateDTO.extAttrs.[N].name
    optional    string    body    名称
  --params.updateDTO.extAttrs.[N].value
    optional    object    body    值
  --params.updateDTO.id
    optional    integer    body    ID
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
  --params.updateDTO.measuringUnitList.[N].basicUnit
    optional    boolean    body    基本单位
  --params.updateDTO.measuringUnitList.[N].conversionRate
    optional    string    body    换算率
  --params.updateDTO.measuringUnitList.[N].createTime.date
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.hours
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.minutes
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.month
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.nanos
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.seconds
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.time
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].createTime.year
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.measuringUnitList.[N].descriptionCn
    optional    string    body    中文描述
  --params.updateDTO.measuringUnitList.[N].descriptionEn
    optional    string    body    英文描述
  --params.updateDTO.measuringUnitList.[N].disableFlag
    optional    boolean    body    失效标识
  --params.updateDTO.measuringUnitList.[N].disabledTime.date
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.hours
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.minutes
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.month
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.nanos
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.seconds
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.time
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].disabledTime.year
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.date
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.hours
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.minutes
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.month
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.nanos
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.seconds
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.time
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].enabledTime.year
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.date
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.hours
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.minutes
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.month
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.nanos
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.seconds
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.time
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].expirationTime.year
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].extAttrMap
    optional    object    body    -
  --params.updateDTO.measuringUnitList.[N].extAttrs.[N].name
    optional    string    body    名称
  --params.updateDTO.measuringUnitList.[N].extAttrs.[N].value
    optional    object    body    值
  --params.updateDTO.measuringUnitList.[N].id
    optional    integer    body    ID
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.updateDTO.measuringUnitList.[N].measuringUnitCode
    optional    string    body    计量单位编码
  --params.updateDTO.measuringUnitList.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.measuringUnitList.[N].name
    optional    string    body    名称
  --params.updateDTO.measuringUnitList.[N].nameEn
    optional    string    body    英文名称
  --params.updateDTO.measuringUnitList.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.measuringUnitList.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.measuringUnitList.[N].unitSymbol
    optional    string    body    单位符号
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.name
    optional    string    body    名称
  --params.updateDTO.nameEn
    optional    string    body    英文名称
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.unitTypeCode
    optional    string    body    单位分类编码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionUnitType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionUnitType --skeleton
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
        "descriptionCn": "string",
        "descriptionEn": "string",
        "disableFlag": false,
        "disabledTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "enabledTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "expirationTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "extAttrMap": {},
        "extAttrs": [
          {
            "name": "string",
            "value": {}
          }
        ],
        "id": 0,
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
        "measuringUnitList": [
          {
            "basicUnit": true,
            "conversionRate": "string",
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
            "descriptionCn": "string",
            "descriptionEn": "string",
            "disableFlag": false,
            "disabledTime": {
              "date": 0,
              "hours": 0,
              "minutes": 0,
              "month": 0,
              "nanos": 0,
              "seconds": 0,
              "time": 0,
              "year": 0
            },
            "enabledTime": {
              "date": 0,
              "hours": 0,
              "minutes": 0,
              "month": 0,
              "nanos": 0,
              "seconds": 0,
              "time": 0,
              "year": 0
            },
            "expirationTime": {
              "date": 0,
              "hours": 0,
              "minutes": 0,
              "month": 0,
              "nanos": 0,
              "seconds": 0,
              "time": 0,
              "year": 0
            },
            "extAttrMap": {},
            "extAttrs": [
              {
                "name": "string",
                "value": {}
              }
            ],
            "id": 0,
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
            "measuringUnitCode": "string",
            "modifier": "string",
            "name": "string",
            "nameEn": "string",
            "needSetNullAttrs": [
              {}
            ],
            "rdmExtensionType": "string",
            "unitSymbol": "string"
          }
        ],
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "unitTypeCode": "string"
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
hcloud IDT UpdateByConditionUnitType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    业务编码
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
  [N].descriptionCn
    string    中文描述
  [N].descriptionEn
    string    英文描述
  [N].disableFlag
    boolean    失效标识
  [N].disabledTime.date
    integer    -
  [N].disabledTime.day
    integer    -
  [N].disabledTime.hours
    integer    -
  [N].disabledTime.minutes
    integer    -
  [N].disabledTime.month
    integer    -
  [N].disabledTime.nanos
    integer    -
  [N].disabledTime.seconds
    integer    -
  [N].disabledTime.time
    integer    -
  [N].disabledTime.timezoneOffset
    integer    -
  [N].disabledTime.year
    integer    -
  [N].enabledTime.date
    integer    -
  [N].enabledTime.day
    integer    -
  [N].enabledTime.hours
    integer    -
  [N].enabledTime.minutes
    integer    -
  [N].enabledTime.month
    integer    -
  [N].enabledTime.nanos
    integer    -
  [N].enabledTime.seconds
    integer    -
  [N].enabledTime.time
    integer    -
  [N].enabledTime.timezoneOffset
    integer    -
  [N].enabledTime.year
    integer    -
  [N].expirationTime.date
    integer    -
  [N].expirationTime.day
    integer    -
  [N].expirationTime.hours
    integer    -
  [N].expirationTime.minutes
    integer    -
  [N].expirationTime.month
    integer    -
  [N].expirationTime.nanos
    integer    -
  [N].expirationTime.seconds
    integer    -
  [N].expirationTime.time
    integer    -
  [N].expirationTime.timezoneOffset
    integer    -
  [N].expirationTime.year
    integer    -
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
    string    类名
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
  [N].measuringUnitList.[N].disabledTime.date
    integer    -
  [N].measuringUnitList.[N].disabledTime.day
    integer    -
  [N].measuringUnitList.[N].disabledTime.hours
    integer    -
  [N].measuringUnitList.[N].disabledTime.minutes
    integer    -
  [N].measuringUnitList.[N].disabledTime.month
    integer    -
  [N].measuringUnitList.[N].disabledTime.nanos
    integer    -
  [N].measuringUnitList.[N].disabledTime.seconds
    integer    -
  [N].measuringUnitList.[N].disabledTime.time
    integer    -
  [N].measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].disabledTime.year
    integer    -
  [N].measuringUnitList.[N].enabledTime.date
    integer    -
  [N].measuringUnitList.[N].enabledTime.day
    integer    -
  [N].measuringUnitList.[N].enabledTime.hours
    integer    -
  [N].measuringUnitList.[N].enabledTime.minutes
    integer    -
  [N].measuringUnitList.[N].enabledTime.month
    integer    -
  [N].measuringUnitList.[N].enabledTime.nanos
    integer    -
  [N].measuringUnitList.[N].enabledTime.seconds
    integer    -
  [N].measuringUnitList.[N].enabledTime.time
    integer    -
  [N].measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].enabledTime.year
    integer    -
  [N].measuringUnitList.[N].expirationTime.date
    integer    -
  [N].measuringUnitList.[N].expirationTime.day
    integer    -
  [N].measuringUnitList.[N].expirationTime.hours
    integer    -
  [N].measuringUnitList.[N].expirationTime.minutes
    integer    -
  [N].measuringUnitList.[N].expirationTime.month
    integer    -
  [N].measuringUnitList.[N].expirationTime.nanos
    integer    -
  [N].measuringUnitList.[N].expirationTime.seconds
    integer    -
  [N].measuringUnitList.[N].expirationTime.time
    integer    -
  [N].measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].expirationTime.year
    integer    -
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
  [N].measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].tenant.className
    string    类名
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
  [N].measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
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
  [N].measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].tenant.securityLevel
    string    安全密级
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
