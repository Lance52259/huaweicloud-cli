# UpdateByConditionClassificationNode

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/ClassificationNode/updateByCondition`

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
  --params.updateDTO.classificationFlag
    optional    string    body    分类标识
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
  --params.updateDTO.enable
    optional    boolean    body    是否有效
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
  --params.updateDTO.extAttrMap
    optional    object    body    -
  --params.updateDTO.extAttrs.[N].name
    optional    string    body    名称
  --params.updateDTO.extAttrs.[N].value
    optional    object    body    值
  --params.updateDTO.id
    optional    integer    body    ID
  --params.updateDTO.instantiable
    optional    boolean    body    是否实例化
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
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.name
    optional    string    body    中文名称
  --params.updateDTO.nameEn
    optional    string    body    NameEn
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.parentNode.clazz
    optional    string    body    类名称
  --params.updateDTO.parentNode.id
    optional    integer    body    ID
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionClassificationNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionClassificationNode --skeleton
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
        "classificationFlag": "string",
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
        "enable": true,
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
        "extAttrMap": {},
        "extAttrs": [
          {
            "name": "string",
            "value": {}
          }
        ],
        "id": 0,
        "instantiable": true,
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
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needSetNullAttrs": [
          {}
        ],
        "parentNode": {
          "clazz": "string",
          "id": 0
        },
        "rdmExtensionType": "string"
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
hcloud IDT UpdateByConditionClassificationNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    编码
  [N].className
    string    类名
  [N].classificationFlag
    string    分类标识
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
  [N].enable
    boolean    是否有效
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
  [N].fullPath
    string    用于存储当前节点全路径
  [N].id
    integer    ID
  [N].instantiable
    boolean    是否实例化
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
  [N].leafFlag
    boolean    是否叶子节点
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    中文名称
  [N].nameEn
    string    NameEn
  [N].parentNode.clazz
    string    类名称
  [N].parentNode.id
    integer    ID
  [N].rawFullPath
    string    用于存储当前节点原始全路径
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].rootNode.clazz
    string    类名称
  [N].rootNode.id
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
    "businessCode": "string",
    "className": "string",
    "classificationFlag": "string",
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
    "enable": true,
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
    "fullPath": "string",
    "id": 0,
    "instantiable": true,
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
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
