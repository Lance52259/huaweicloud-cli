# UpdateByConditionLifecycleTemplate

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecycleTemplate/updateByCondition`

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
  --params.updateDTO.branch.createTime.date
    optional    integer    body    -
  --params.updateDTO.branch.createTime.hours
    optional    integer    body    -
  --params.updateDTO.branch.createTime.minutes
    optional    integer    body    -
  --params.updateDTO.branch.createTime.month
    optional    integer    body    -
  --params.updateDTO.branch.createTime.nanos
    optional    integer    body    -
  --params.updateDTO.branch.createTime.seconds
    optional    integer    body    -
  --params.updateDTO.branch.createTime.time
    optional    integer    body    -
  --params.updateDTO.branch.createTime.year
    optional    integer    body    -
  --params.updateDTO.branch.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.branch.id
    optional    integer    body    ID
  --params.updateDTO.branch.lastUpdateTime.date
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.hours
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.minutes
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.month
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.nanos
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.seconds
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.time
    optional    integer    body    -
  --params.updateDTO.branch.lastUpdateTime.year
    optional    integer    body    -
  --params.updateDTO.branch.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.branch.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.branch.rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.checkOutTime.date
    optional    integer    body    -
  --params.updateDTO.checkOutTime.hours
    optional    integer    body    -
  --params.updateDTO.checkOutTime.minutes
    optional    integer    body    -
  --params.updateDTO.checkOutTime.month
    optional    integer    body    -
  --params.updateDTO.checkOutTime.nanos
    optional    integer    body    -
  --params.updateDTO.checkOutTime.seconds
    optional    integer    body    -
  --params.updateDTO.checkOutTime.time
    optional    integer    body    -
  --params.updateDTO.checkOutTime.year
    optional    integer    body    -
  --params.updateDTO.checkOutUserName
    optional    string    body    检出人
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
  --params.updateDTO.extAttrMap
    optional    object    body    -
  --params.updateDTO.extAttrs.[N].name
    optional    string    body    名称
  --params.updateDTO.extAttrs.[N].value
    optional    object    body    值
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
  --params.updateDTO.lifecyclePhaseList.[N].createTime.date
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.hours
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.minutes
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.month
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.nanos
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.seconds
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.time
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].createTime.year
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.lifecyclePhaseList.[N].description
    optional    string    body    描述
  --params.updateDTO.lifecyclePhaseList.[N].id
    optional    integer    body    ID
  --params.updateDTO.lifecyclePhaseList.[N].kiaguid
    optional    string    body    关键信息资产ID
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.updateDTO.lifecyclePhaseList.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.lifecyclePhaseList.[N].name
    optional    string    body    名称
  --params.updateDTO.lifecyclePhaseList.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.lifecyclePhaseList.[N].order
    optional    integer    body    顺序
  --params.updateDTO.lifecyclePhaseList.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.lifecyclePhaseList.[N].securityLevel
    optional    string    body    安全级别
  --params.updateDTO.lifecyclePhaseList.[N].state.clazz
    optional    string    body    类名称
  --params.updateDTO.lifecyclePhaseList.[N].state.id
    optional    integer    body    ID
  --params.updateDTO.lifecyclePhaseList.[N].stateMachine.[N]
    optional    array<object>    body    状态机
  --params.updateDTO.master.category
    optional    string    body    分类
  --params.updateDTO.master.createTime.date
    optional    integer    body    -
  --params.updateDTO.master.createTime.hours
    optional    integer    body    -
  --params.updateDTO.master.createTime.minutes
    optional    integer    body    -
  --params.updateDTO.master.createTime.month
    optional    integer    body    -
  --params.updateDTO.master.createTime.nanos
    optional    integer    body    -
  --params.updateDTO.master.createTime.seconds
    optional    integer    body    -
  --params.updateDTO.master.createTime.time
    optional    integer    body    -
  --params.updateDTO.master.createTime.year
    optional    integer    body    -
  --params.updateDTO.master.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.master.disableFlag
    optional    boolean    body    失效标识
  --params.updateDTO.master.disabledTime.date
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.hours
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.minutes
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.month
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.nanos
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.seconds
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.time
    optional    integer    body    -
  --params.updateDTO.master.disabledTime.year
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.date
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.hours
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.minutes
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.month
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.nanos
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.seconds
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.time
    optional    integer    body    -
  --params.updateDTO.master.enabledTime.year
    optional    integer    body    -
  --params.updateDTO.master.id
    optional    integer    body    ID
  --params.updateDTO.master.lastUpdateTime.date
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.hours
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.minutes
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.month
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.nanos
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.seconds
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.time
    optional    integer    body    -
  --params.updateDTO.master.lastUpdateTime.year
    optional    integer    body    -
  --params.updateDTO.master.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.master.name
    optional    string    body    名称
  --params.updateDTO.master.nameEn
    optional    string    body    英文名称
  --params.updateDTO.master.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.master.rdmExtensionType
    optional    string    body    扩展类型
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
  --params.updateDTO.reserved.[N]
    optional    array<object>    body    保留字段
  --params.updateDTO.securityLevel
    optional    string    body    安全级别
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionLifecycleTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionLifecycleTemplate --skeleton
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
        "branch": {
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
          "modifier": "string",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "string"
        },
        "checkOutTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "checkOutUserName": "string",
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
        "extAttrMap": {},
        "extAttrs": [
          {
            "name": "string",
            "value": {}
          }
        ],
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
        "lifecyclePhaseList": [
          {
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
            "modifier": "string",
            "name": "string",
            "needSetNullAttrs": [
              {}
            ],
            "order": 0,
            "rdmExtensionType": "string",
            "securityLevel": "string",
            "state": {
              "clazz": "string",
              "id": 0
            },
            "stateMachine": [
              {}
            ]
          }
        ],
        "master": {
          "category": "string",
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
          "modifier": "string",
          "name": "string",
          "nameEn": "string",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "string"
        },
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "reserved": [
          {}
        ],
        "securityLevel": "string"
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
hcloud IDT UpdateByConditionLifecycleTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].branch.className
    string    类名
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.rdmDeleteFlag
    integer    是否删除标识
  [N].branch.rdmExtensionType
    string    扩展类型
  [N].branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].branch.tenant.className
    string    类名
  [N].branch.tenant.code
    string    租户编码
  [N].branch.tenant.createTime.date
    integer    -
  [N].branch.tenant.createTime.day
    integer    -
  [N].branch.tenant.createTime.hours
    integer    -
  [N].branch.tenant.createTime.minutes
    integer    -
  [N].branch.tenant.createTime.month
    integer    -
  [N].branch.tenant.createTime.nanos
    integer    -
  [N].branch.tenant.createTime.seconds
    integer    -
  [N].branch.tenant.createTime.time
    integer    -
  [N].branch.tenant.createTime.timezoneOffset
    integer    -
  [N].branch.tenant.createTime.year
    integer    -
  [N].branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].branch.tenant.description
    string    描述
  [N].branch.tenant.disableFlag
    boolean    失效标识
  [N].branch.tenant.id
    integer    ID
  [N].branch.tenant.kiaguid
    string    KIA密级
  [N].branch.tenant.lastUpdateTime.date
    integer    -
  [N].branch.tenant.lastUpdateTime.day
    integer    -
  [N].branch.tenant.lastUpdateTime.hours
    integer    -
  [N].branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].branch.tenant.lastUpdateTime.month
    integer    -
  [N].branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].branch.tenant.lastUpdateTime.time
    integer    -
  [N].branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].branch.tenant.lastUpdateTime.year
    integer    -
  [N].branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.tenant.name
    string    名称
  [N].branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].branch.tenant.rdmExtensionType
    string    扩展类型
  [N].branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].branch.tenant.securityLevel
    string    安全密级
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
  [N].descriptionEn
    string    英文描述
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
    boolean    最新有效
  [N].latestIteration
    boolean    最新迭代
  [N].latestVersion
    boolean    最新版本
  [N].lifecyclePhaseList.[N].className
    string    类名
  [N].lifecyclePhaseList.[N].createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].description
    string    描述
  [N].lifecyclePhaseList.[N].id
    integer    ID
  [N].lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].name
    string    名称
  [N].lifecyclePhaseList.[N].order
    integer    顺序
  [N].lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].securityLevel
    string    安全密级
  [N].lifecyclePhaseList.[N].state.businessCode
    string    编码
  [N].lifecyclePhaseList.[N].state.className
    string    类名
  [N].lifecyclePhaseList.[N].state.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.description
    string    中文描述
  [N].lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  [N].lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].state.extAttrMap
    object    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  [N].lifecyclePhaseList.[N].state.id
    integer    ID
  [N].lifecyclePhaseList.[N].state.internalName
    string    内部名称
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.name
    string    中文名称
  [N].lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  [N].lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.tenant.className
    string    类名
  [N].lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  [N].lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].lifecyclePhaseList.[N].state.tenant.description
    string    描述
  [N].lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  [N].lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.tenant.name
    string    名称
  [N].lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  [N].lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  [N].lifecyclePhaseList.[N].template.clazz
    string    类名称
  [N].lifecyclePhaseList.[N].template.id
    integer    ID
  [N].lifecyclePhaseList.[N].tenant.className
    string    类名
  [N].lifecyclePhaseList.[N].tenant.code
    string    租户编码
  [N].lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].lifecyclePhaseList.[N].tenant.description
    string    描述
  [N].lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].tenant.id
    integer    ID
  [N].lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].tenant.name
    string    名称
  [N].lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  [N].master.businessCode
    string    编码
  [N].master.category
    string    分类
  [N].master.className
    string    类名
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.disableFlag
    boolean    失效标识
  [N].master.disabledTime.date
    integer    -
  [N].master.disabledTime.day
    integer    -
  [N].master.disabledTime.hours
    integer    -
  [N].master.disabledTime.minutes
    integer    -
  [N].master.disabledTime.month
    integer    -
  [N].master.disabledTime.nanos
    integer    -
  [N].master.disabledTime.seconds
    integer    -
  [N].master.disabledTime.time
    integer    -
  [N].master.disabledTime.timezoneOffset
    integer    -
  [N].master.disabledTime.year
    integer    -
  [N].master.enabledTime.date
    integer    -
  [N].master.enabledTime.day
    integer    -
  [N].master.enabledTime.hours
    integer    -
  [N].master.enabledTime.minutes
    integer    -
  [N].master.enabledTime.month
    integer    -
  [N].master.enabledTime.nanos
    integer    -
  [N].master.enabledTime.seconds
    integer    -
  [N].master.enabledTime.time
    integer    -
  [N].master.enabledTime.timezoneOffset
    integer    -
  [N].master.enabledTime.year
    integer    -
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.name
    string    名称
  [N].master.nameEn
    string    英文名称
  [N].master.rdmDeleteFlag
    integer    是否删除标识
  [N].master.rdmExtensionType
    string    扩展类型
  [N].master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tenant.className
    string    类名
  [N].master.tenant.code
    string    租户编码
  [N].master.tenant.createTime.date
    integer    -
  [N].master.tenant.createTime.day
    integer    -
  [N].master.tenant.createTime.hours
    integer    -
  [N].master.tenant.createTime.minutes
    integer    -
  [N].master.tenant.createTime.month
    integer    -
  [N].master.tenant.createTime.nanos
    integer    -
  [N].master.tenant.createTime.seconds
    integer    -
  [N].master.tenant.createTime.time
    integer    -
  [N].master.tenant.createTime.timezoneOffset
    integer    -
  [N].master.tenant.createTime.year
    integer    -
  [N].master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tenant.dataSource
    string    租户使用的数据源名称
  [N].master.tenant.description
    string    描述
  [N].master.tenant.disableFlag
    boolean    失效标识
  [N].master.tenant.id
    integer    ID
  [N].master.tenant.kiaguid
    string    KIA密级
  [N].master.tenant.lastUpdateTime.date
    integer    -
  [N].master.tenant.lastUpdateTime.day
    integer    -
  [N].master.tenant.lastUpdateTime.hours
    integer    -
  [N].master.tenant.lastUpdateTime.minutes
    integer    -
  [N].master.tenant.lastUpdateTime.month
    integer    -
  [N].master.tenant.lastUpdateTime.nanos
    integer    -
  [N].master.tenant.lastUpdateTime.seconds
    integer    -
  [N].master.tenant.lastUpdateTime.time
    integer    -
  [N].master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.tenant.lastUpdateTime.year
    integer    -
  [N].master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tenant.name
    string    名称
  [N].master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].master.tenant.rdmExtensionType
    string    扩展类型
  [N].master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tenant.securityLevel
    string    安全密级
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
  [N].reserved.[N]
    array<object>    保留字段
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
    "lifecyclePhaseList": [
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
    ],
    "master": {
      "businessCode": "string",
      "category": "string",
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
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "reserved": [
      {}
    ],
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
