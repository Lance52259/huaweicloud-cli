# UpdateByConditionLifecycleTemplateLink

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecycleTemplateLink/updateByCondition`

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
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionLifecycleTemplateLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionLifecycleTemplateLink --skeleton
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
hcloud IDT UpdateByConditionLifecycleTemplateLink --cli-profile=profileName --cli-jsonInput=request.json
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
    string    实体描述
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
  [N].name
    string    实体姓名
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.branch.className
    string    类名
  [N].source.branch.createTime.date
    integer    -
  [N].source.branch.createTime.day
    integer    -
  [N].source.branch.createTime.hours
    integer    -
  [N].source.branch.createTime.minutes
    integer    -
  [N].source.branch.createTime.month
    integer    -
  [N].source.branch.createTime.nanos
    integer    -
  [N].source.branch.createTime.seconds
    integer    -
  [N].source.branch.createTime.time
    integer    -
  [N].source.branch.createTime.timezoneOffset
    integer    -
  [N].source.branch.createTime.year
    integer    -
  [N].source.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.branch.id
    integer    ID
  [N].source.branch.lastUpdateTime.date
    integer    -
  [N].source.branch.lastUpdateTime.day
    integer    -
  [N].source.branch.lastUpdateTime.hours
    integer    -
  [N].source.branch.lastUpdateTime.minutes
    integer    -
  [N].source.branch.lastUpdateTime.month
    integer    -
  [N].source.branch.lastUpdateTime.nanos
    integer    -
  [N].source.branch.lastUpdateTime.seconds
    integer    -
  [N].source.branch.lastUpdateTime.time
    integer    -
  [N].source.branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.branch.lastUpdateTime.year
    integer    -
  [N].source.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.branch.rdmDeleteFlag
    integer    是否删除标识
  [N].source.branch.rdmExtensionType
    string    扩展类型
  [N].source.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.branch.tenant.className
    string    类名
  [N].source.branch.tenant.code
    string    租户编码
  [N].source.branch.tenant.createTime.date
    integer    -
  [N].source.branch.tenant.createTime.day
    integer    -
  [N].source.branch.tenant.createTime.hours
    integer    -
  [N].source.branch.tenant.createTime.minutes
    integer    -
  [N].source.branch.tenant.createTime.month
    integer    -
  [N].source.branch.tenant.createTime.nanos
    integer    -
  [N].source.branch.tenant.createTime.seconds
    integer    -
  [N].source.branch.tenant.createTime.time
    integer    -
  [N].source.branch.tenant.createTime.timezoneOffset
    integer    -
  [N].source.branch.tenant.createTime.year
    integer    -
  [N].source.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.branch.tenant.description
    string    描述
  [N].source.branch.tenant.disableFlag
    boolean    失效标识
  [N].source.branch.tenant.id
    integer    ID
  [N].source.branch.tenant.kiaguid
    string    KIA密级
  [N].source.branch.tenant.lastUpdateTime.date
    integer    -
  [N].source.branch.tenant.lastUpdateTime.day
    integer    -
  [N].source.branch.tenant.lastUpdateTime.hours
    integer    -
  [N].source.branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.branch.tenant.lastUpdateTime.month
    integer    -
  [N].source.branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.branch.tenant.lastUpdateTime.time
    integer    -
  [N].source.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.branch.tenant.lastUpdateTime.year
    integer    -
  [N].source.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.branch.tenant.name
    string    名称
  [N].source.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.branch.tenant.rdmExtensionType
    string    扩展类型
  [N].source.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.branch.tenant.securityLevel
    string    安全密级
  [N].source.branch.version
    string    大版本号
  [N].source.checkOutTime.date
    integer    -
  [N].source.checkOutTime.day
    integer    -
  [N].source.checkOutTime.hours
    integer    -
  [N].source.checkOutTime.minutes
    integer    -
  [N].source.checkOutTime.month
    integer    -
  [N].source.checkOutTime.nanos
    integer    -
  [N].source.checkOutTime.seconds
    integer    -
  [N].source.checkOutTime.time
    integer    -
  [N].source.checkOutTime.timezoneOffset
    integer    -
  [N].source.checkOutTime.year
    integer    -
  [N].source.checkOutUserName
    string    检出人
  [N].source.className
    string    类名
  [N].source.createTime.date
    integer    -
  [N].source.createTime.day
    integer    -
  [N].source.createTime.hours
    integer    -
  [N].source.createTime.minutes
    integer    -
  [N].source.createTime.month
    integer    -
  [N].source.createTime.nanos
    integer    -
  [N].source.createTime.seconds
    integer    -
  [N].source.createTime.time
    integer    -
  [N].source.createTime.timezoneOffset
    integer    -
  [N].source.createTime.year
    integer    -
  [N].source.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.description
    string    描述
  [N].source.descriptionEn
    string    英文描述
  [N].source.extAttrMap
    object    -
  [N].source.extAttrs.[N].className
    string    类名
  [N].source.extAttrs.[N].createTime.date
    integer    -
  [N].source.extAttrs.[N].createTime.day
    integer    -
  [N].source.extAttrs.[N].createTime.hours
    integer    -
  [N].source.extAttrs.[N].createTime.minutes
    integer    -
  [N].source.extAttrs.[N].createTime.month
    integer    -
  [N].source.extAttrs.[N].createTime.nanos
    integer    -
  [N].source.extAttrs.[N].createTime.seconds
    integer    -
  [N].source.extAttrs.[N].createTime.time
    integer    -
  [N].source.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].source.extAttrs.[N].createTime.year
    integer    -
  [N].source.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.extAttrs.[N].id
    integer    ID
  [N].source.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].source.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.extAttrs.[N].name
    string    名称
  [N].source.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].source.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].source.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.extAttrs.[N].tenant.className
    string    类名
  [N].source.extAttrs.[N].tenant.code
    string    租户编码
  [N].source.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].source.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.extAttrs.[N].tenant.description
    string    描述
  [N].source.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.extAttrs.[N].tenant.id
    integer    ID
  [N].source.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].source.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.extAttrs.[N].tenant.name
    string    名称
  [N].source.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].source.extAttrs.[N].type
    string    类型
  [N].source.extAttrs.[N].value
    object    值
  [N].source.id
    integer    ID
  [N].source.iteration
    integer    迭代版本
  [N].source.kiaguid
    string    KIA密级
  [N].source.lastUpdateTime.date
    integer    -
  [N].source.lastUpdateTime.day
    integer    -
  [N].source.lastUpdateTime.hours
    integer    -
  [N].source.lastUpdateTime.minutes
    integer    -
  [N].source.lastUpdateTime.month
    integer    -
  [N].source.lastUpdateTime.nanos
    integer    -
  [N].source.lastUpdateTime.seconds
    integer    -
  [N].source.lastUpdateTime.time
    integer    -
  [N].source.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lastUpdateTime.year
    integer    -
  [N].source.latest
    boolean    最新有效
  [N].source.latestIteration
    boolean    最新迭代
  [N].source.latestVersion
    boolean    最新版本
  [N].source.lifecyclePhaseList.[N].className
    string    类名
  [N].source.lifecyclePhaseList.[N].createTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].createTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].description
    string    描述
  [N].source.lifecyclePhaseList.[N].id
    integer    ID
  [N].source.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].name
    string    名称
  [N].source.lifecyclePhaseList.[N].order
    integer    顺序
  [N].source.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].source.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  [N].source.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  [N].source.lifecyclePhaseList.[N].state.businessCode
    string    编码
  [N].source.lifecyclePhaseList.[N].state.className
    string    类名
  [N].source.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.description
    string    中文描述
  [N].source.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  [N].source.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  [N].source.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  [N].source.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  [N].source.lifecyclePhaseList.[N].state.id
    integer    ID
  [N].source.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.name
    string    中文名称
  [N].source.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  [N].source.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].source.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  [N].source.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  [N].source.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  [N].source.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  [N].source.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  [N].source.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  [N].source.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].source.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  [N].source.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  [N].source.lifecyclePhaseList.[N].template.clazz
    string    类名称
  [N].source.lifecyclePhaseList.[N].template.id
    integer    ID
  [N].source.lifecyclePhaseList.[N].tenant.className
    string    类名
  [N].source.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  [N].source.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.lifecyclePhaseList.[N].tenant.description
    string    描述
  [N].source.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.lifecyclePhaseList.[N].tenant.id
    integer    ID
  [N].source.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.lifecyclePhaseList.[N].tenant.name
    string    名称
  [N].source.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  [N].source.master.businessCode
    string    编码
  [N].source.master.category
    string    分类
  [N].source.master.className
    string    类名
  [N].source.master.createTime.date
    integer    -
  [N].source.master.createTime.day
    integer    -
  [N].source.master.createTime.hours
    integer    -
  [N].source.master.createTime.minutes
    integer    -
  [N].source.master.createTime.month
    integer    -
  [N].source.master.createTime.nanos
    integer    -
  [N].source.master.createTime.seconds
    integer    -
  [N].source.master.createTime.time
    integer    -
  [N].source.master.createTime.timezoneOffset
    integer    -
  [N].source.master.createTime.year
    integer    -
  [N].source.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.master.disableFlag
    boolean    失效标识
  [N].source.master.disabledTime.date
    integer    -
  [N].source.master.disabledTime.day
    integer    -
  [N].source.master.disabledTime.hours
    integer    -
  [N].source.master.disabledTime.minutes
    integer    -
  [N].source.master.disabledTime.month
    integer    -
  [N].source.master.disabledTime.nanos
    integer    -
  [N].source.master.disabledTime.seconds
    integer    -
  [N].source.master.disabledTime.time
    integer    -
  [N].source.master.disabledTime.timezoneOffset
    integer    -
  [N].source.master.disabledTime.year
    integer    -
  [N].source.master.enabledTime.date
    integer    -
  [N].source.master.enabledTime.day
    integer    -
  [N].source.master.enabledTime.hours
    integer    -
  [N].source.master.enabledTime.minutes
    integer    -
  [N].source.master.enabledTime.month
    integer    -
  [N].source.master.enabledTime.nanos
    integer    -
  [N].source.master.enabledTime.seconds
    integer    -
  [N].source.master.enabledTime.time
    integer    -
  [N].source.master.enabledTime.timezoneOffset
    integer    -
  [N].source.master.enabledTime.year
    integer    -
  [N].source.master.id
    integer    ID
  [N].source.master.lastUpdateTime.date
    integer    -
  [N].source.master.lastUpdateTime.day
    integer    -
  [N].source.master.lastUpdateTime.hours
    integer    -
  [N].source.master.lastUpdateTime.minutes
    integer    -
  [N].source.master.lastUpdateTime.month
    integer    -
  [N].source.master.lastUpdateTime.nanos
    integer    -
  [N].source.master.lastUpdateTime.seconds
    integer    -
  [N].source.master.lastUpdateTime.time
    integer    -
  [N].source.master.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.master.lastUpdateTime.year
    integer    -
  [N].source.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.master.name
    string    名称
  [N].source.master.nameEn
    string    英文名称
  [N].source.master.rdmDeleteFlag
    integer    是否删除标识
  [N].source.master.rdmExtensionType
    string    扩展类型
  [N].source.master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.master.tenant.className
    string    类名
  [N].source.master.tenant.code
    string    租户编码
  [N].source.master.tenant.createTime.date
    integer    -
  [N].source.master.tenant.createTime.day
    integer    -
  [N].source.master.tenant.createTime.hours
    integer    -
  [N].source.master.tenant.createTime.minutes
    integer    -
  [N].source.master.tenant.createTime.month
    integer    -
  [N].source.master.tenant.createTime.nanos
    integer    -
  [N].source.master.tenant.createTime.seconds
    integer    -
  [N].source.master.tenant.createTime.time
    integer    -
  [N].source.master.tenant.createTime.timezoneOffset
    integer    -
  [N].source.master.tenant.createTime.year
    integer    -
  [N].source.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.master.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.master.tenant.description
    string    描述
  [N].source.master.tenant.disableFlag
    boolean    失效标识
  [N].source.master.tenant.id
    integer    ID
  [N].source.master.tenant.kiaguid
    string    KIA密级
  [N].source.master.tenant.lastUpdateTime.date
    integer    -
  [N].source.master.tenant.lastUpdateTime.day
    integer    -
  [N].source.master.tenant.lastUpdateTime.hours
    integer    -
  [N].source.master.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.master.tenant.lastUpdateTime.month
    integer    -
  [N].source.master.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.master.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.master.tenant.lastUpdateTime.time
    integer    -
  [N].source.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.master.tenant.lastUpdateTime.year
    integer    -
  [N].source.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.master.tenant.name
    string    名称
  [N].source.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.master.tenant.rdmExtensionType
    string    扩展类型
  [N].source.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.master.tenant.securityLevel
    string    安全密级
  [N].source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.name
    string    名称
  [N].source.nameEn
    string    英文名称
  [N].source.rdmDeleteFlag
    integer    是否删除标识
  [N].source.rdmExtensionType
    string    扩展类型
  [N].source.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.reserved.[N]
    array<object>    保留字段
  [N].source.securityLevel
    string    安全密级
  [N].source.tenant.className
    string    类名
  [N].source.tenant.code
    string    租户编码
  [N].source.tenant.createTime.date
    integer    -
  [N].source.tenant.createTime.day
    integer    -
  [N].source.tenant.createTime.hours
    integer    -
  [N].source.tenant.createTime.minutes
    integer    -
  [N].source.tenant.createTime.month
    integer    -
  [N].source.tenant.createTime.nanos
    integer    -
  [N].source.tenant.createTime.seconds
    integer    -
  [N].source.tenant.createTime.time
    integer    -
  [N].source.tenant.createTime.timezoneOffset
    integer    -
  [N].source.tenant.createTime.year
    integer    -
  [N].source.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.tenant.description
    string    描述
  [N].source.tenant.disableFlag
    boolean    失效标识
  [N].source.tenant.id
    integer    ID
  [N].source.tenant.kiaguid
    string    KIA密级
  [N].source.tenant.lastUpdateTime.date
    integer    -
  [N].source.tenant.lastUpdateTime.day
    integer    -
  [N].source.tenant.lastUpdateTime.hours
    integer    -
  [N].source.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.tenant.lastUpdateTime.month
    integer    -
  [N].source.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.tenant.lastUpdateTime.time
    integer    -
  [N].source.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.tenant.lastUpdateTime.year
    integer    -
  [N].source.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.tenant.name
    string    名称
  [N].source.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.tenant.rdmExtensionType
    string    扩展类型
  [N].source.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.tenant.securityLevel
    string    安全密级
  [N].source.version
    string    版本号
  [N].source.versionCode
    integer    业务版本内码
  [N].source.workingCopy
    boolean    是否已检出
  [N].source.workingState.alias
    string    -
  [N].source.workingState.cnName
    string    中文名称
  [N].source.workingState.code
    string    编码
  [N].source.workingState.enName
    string    英文名
  [N].target.applicationNameEn
    string    所属应用英文名称
  [N].target.className
    string    类名
  [N].target.createTime.date
    integer    -
  [N].target.createTime.day
    integer    -
  [N].target.createTime.hours
    integer    -
  [N].target.createTime.minutes
    integer    -
  [N].target.createTime.month
    integer    -
  [N].target.createTime.nanos
    integer    -
  [N].target.createTime.seconds
    integer    -
  [N].target.createTime.time
    integer    -
  [N].target.createTime.timezoneOffset
    integer    -
  [N].target.createTime.year
    integer    -
  [N].target.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.curLifecycleTemplateAttached.[N]
    array<object>    当前绑定的生命周期模板信息
  [N].target.description
    string    描述
  [N].target.descriptionEn
    string    英文描述
  [N].target.designDefaultUnit.[N]
    array<object>    设计态默认单位
  [N].target.displayFlag
    boolean    是否实例界面展示
  [N].target.entityClass
    string    实体类定义
  [N].target.entityNumber
    string    编码
  [N].target.entityRunningVersion
    string    实体在租户环境运行中的版本
  [N].target.entityType
    string    模型业务类型
  [N].target.entityVersion
    string    实体大版本
  [N].target.exaShared
    boolean    扩展属性存储类型：true-共享，false-独享
  [N].target.extAttrConfig.[N]
    array<object>    扩展属性配置列表
  [N].target.extAttrMap
    object    -
  [N].target.extAttrs.[N].className
    string    类名
  [N].target.extAttrs.[N].createTime.date
    integer    -
  [N].target.extAttrs.[N].createTime.day
    integer    -
  [N].target.extAttrs.[N].createTime.hours
    integer    -
  [N].target.extAttrs.[N].createTime.minutes
    integer    -
  [N].target.extAttrs.[N].createTime.month
    integer    -
  [N].target.extAttrs.[N].createTime.nanos
    integer    -
  [N].target.extAttrs.[N].createTime.seconds
    integer    -
  [N].target.extAttrs.[N].createTime.time
    integer    -
  [N].target.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].target.extAttrs.[N].createTime.year
    integer    -
  [N].target.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.extAttrs.[N].id
    integer    ID
  [N].target.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].target.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].target.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.extAttrs.[N].name
    string    名称
  [N].target.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].target.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].target.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.extAttrs.[N].tenant.className
    string    类名
  [N].target.extAttrs.[N].tenant.code
    string    租户编码
  [N].target.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].target.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].target.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].target.extAttrs.[N].tenant.description
    string    描述
  [N].target.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].target.extAttrs.[N].tenant.id
    integer    ID
  [N].target.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].target.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].target.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.extAttrs.[N].tenant.name
    string    名称
  [N].target.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].target.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].target.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].target.extAttrs.[N].type
    string    类型
  [N].target.extAttrs.[N].value
    object    值
  [N].target.fullPath
    string    用于存储当前节点全路径
  [N].target.graphIndex
    boolean    是否入图
  [N].target.graphLabel
    string    入图标识
  [N].target.id
    integer    ID
  [N].target.inheritAttachTemplate
    boolean    继承附加模板
  [N].target.innerModel
    boolean    是否内部模型
  [N].target.kiaguid
    string    KIA密级
  [N].target.lastUpdateTime.date
    integer    -
  [N].target.lastUpdateTime.day
    integer    -
  [N].target.lastUpdateTime.hours
    integer    -
  [N].target.lastUpdateTime.minutes
    integer    -
  [N].target.lastUpdateTime.month
    integer    -
  [N].target.lastUpdateTime.nanos
    integer    -
  [N].target.lastUpdateTime.seconds
    integer    -
  [N].target.lastUpdateTime.time
    integer    -
  [N].target.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.lastUpdateTime.year
    integer    -
  [N].target.leafFlag
    boolean    是否叶子节点
  [N].target.lifecycleTemplateAttached.[N]
    array<object>    实体绑定的生命周期模板信息
  [N].target.linkxSyncFlag
    boolean    同步Linkx标识
  [N].target.locationAttached
    string    树形节点全路径绑定属性
  [N].target.logicalNumber
    string    DMAP实体逻辑编码
  [N].target.modelType
    string    实体的类型
  [N].target.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.name
    string    名称
  [N].target.nameEn
    string    英文名称
  [N].target.parentNode.clazz
    string    类名称
  [N].target.parentNode.id
    integer    ID
  [N].target.rawFullPath
    string    用于存储当前节点原始全路径
  [N].target.rdmDeleteFlag
    integer    是否删除标识
  [N].target.rdmExtensionType
    string    扩展类型
  [N].target.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.relationshipType
    string    关系实体类型
  [N].target.rootNode.clazz
    string    类名称
  [N].target.rootNode.id
    integer    ID
  [N].target.runTimeDefaultUnit.[N]
    array<object>    运行态默认单位
  [N].target.securityLevel
    string    安全密级
  [N].target.source.clazz
    string    类名称
  [N].target.source.id
    integer    ID
  [N].target.sourceAlias
    string    关系类型源实体别名
  [N].target.tableName
    string    表名称
  [N].target.target.clazz
    string    类名称
  [N].target.target.id
    integer    ID
  [N].target.targetAlias
    string    关系类型目标实体别名
  [N].target.tenant.className
    string    类名
  [N].target.tenant.code
    string    租户编码
  [N].target.tenant.createTime.date
    integer    -
  [N].target.tenant.createTime.day
    integer    -
  [N].target.tenant.createTime.hours
    integer    -
  [N].target.tenant.createTime.minutes
    integer    -
  [N].target.tenant.createTime.month
    integer    -
  [N].target.tenant.createTime.nanos
    integer    -
  [N].target.tenant.createTime.seconds
    integer    -
  [N].target.tenant.createTime.time
    integer    -
  [N].target.tenant.createTime.timezoneOffset
    integer    -
  [N].target.tenant.createTime.year
    integer    -
  [N].target.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.tenant.dataSource
    string    租户使用的数据源名称
  [N].target.tenant.description
    string    描述
  [N].target.tenant.disableFlag
    boolean    失效标识
  [N].target.tenant.id
    integer    ID
  [N].target.tenant.kiaguid
    string    KIA密级
  [N].target.tenant.lastUpdateTime.date
    integer    -
  [N].target.tenant.lastUpdateTime.day
    integer    -
  [N].target.tenant.lastUpdateTime.hours
    integer    -
  [N].target.tenant.lastUpdateTime.minutes
    integer    -
  [N].target.tenant.lastUpdateTime.month
    integer    -
  [N].target.tenant.lastUpdateTime.nanos
    integer    -
  [N].target.tenant.lastUpdateTime.seconds
    integer    -
  [N].target.tenant.lastUpdateTime.time
    integer    -
  [N].target.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.tenant.lastUpdateTime.year
    integer    -
  [N].target.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.tenant.name
    string    名称
  [N].target.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].target.tenant.rdmExtensionType
    string    扩展类型
  [N].target.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.securityLevel
    string    安全密级
  [N].target.updateRelation
    boolean    是否同步更新关系
  [N].target.versionId
    string    版本UUID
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
    "source": {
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
    },
    "target": {
      "applicationNameEn": "string",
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
      "curLifecycleTemplateAttached": [
        {}
      ],
      "description": "string",
      "descriptionEn": "string",
      "designDefaultUnit": [
        {}
      ],
      "displayFlag": true,
      "entityClass": "string",
      "entityNumber": "string",
      "entityRunningVersion": "string",
      "entityType": "string",
      "entityVersion": "string",
      "exaShared": true,
      "extAttrConfig": [
        {}
      ],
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
      "graphIndex": false,
      "graphLabel": "string",
      "id": 0,
      "inheritAttachTemplate": true,
      "innerModel": true,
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
      "lifecycleTemplateAttached": [
        {}
      ],
      "linkxSyncFlag": true,
      "locationAttached": "string",
      "logicalNumber": "string",
      "modelType": "string",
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
      "relationshipType": "string",
      "rootNode": {
        "clazz": "string",
        "id": 0
      },
      "runTimeDefaultUnit": [
        {}
      ],
      "securityLevel": "string",
      "source": {
        "clazz": "string",
        "id": 0
      },
      "sourceAlias": "string",
      "tableName": "string",
      "target": {
        "clazz": "string",
        "id": 0
      },
      "targetAlias": "string",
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
      "updateRelation": true,
      "versionId": "string"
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
