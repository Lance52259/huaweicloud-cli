# UpdateByConditionXdmSearchServDefineApi

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServDefineAPI/updateByCondition`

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
  --params.updateDTO.apicenterInfoId
    optional    string    body    api中心数据id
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
  --params.updateDTO.loadDataSql
    optional    string    body    保存自动生成数据接入的sql
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.relationPath
    optional    string    body    保存服务配置选择的关系路径
  --params.updateDTO.scriptBody
    optional    string    body    脚本
  --params.updateDTO.searchServDefine.clazz
    optional    string    body    类名称
  --params.updateDTO.searchServDefine.id
    optional    integer    body    ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionXdmSearchServDefineApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionXdmSearchServDefineApi --skeleton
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
        "apicenterInfoId": "string",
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
        "loadDataSql": "string",
        "modifier": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "relationPath": "string",
        "scriptBody": "string",
        "searchServDefine": {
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
hcloud IDT UpdateByConditionXdmSearchServDefineApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].apicenterInfoId
    string    api中心数据id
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
  [N].loadDataSql
    string    保存自动生成数据接入的sql
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].relationPath
    string    保存服务配置选择的关系路径
  [N].scriptBody
    string    脚本
  [N].searchServDefine.branch.className
    string    类名
  [N].searchServDefine.branch.createTime.date
    integer    -
  [N].searchServDefine.branch.createTime.day
    integer    -
  [N].searchServDefine.branch.createTime.hours
    integer    -
  [N].searchServDefine.branch.createTime.minutes
    integer    -
  [N].searchServDefine.branch.createTime.month
    integer    -
  [N].searchServDefine.branch.createTime.nanos
    integer    -
  [N].searchServDefine.branch.createTime.seconds
    integer    -
  [N].searchServDefine.branch.createTime.time
    integer    -
  [N].searchServDefine.branch.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.branch.createTime.year
    integer    -
  [N].searchServDefine.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.branch.id
    integer    ID
  [N].searchServDefine.branch.lastUpdateTime.date
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.day
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.month
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.time
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.branch.lastUpdateTime.year
    integer    -
  [N].searchServDefine.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.branch.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.branch.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.branch.tenant.className
    string    类名
  [N].searchServDefine.branch.tenant.code
    string    租户编码
  [N].searchServDefine.branch.tenant.createTime.date
    integer    -
  [N].searchServDefine.branch.tenant.createTime.day
    integer    -
  [N].searchServDefine.branch.tenant.createTime.hours
    integer    -
  [N].searchServDefine.branch.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.branch.tenant.createTime.month
    integer    -
  [N].searchServDefine.branch.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.branch.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.branch.tenant.createTime.time
    integer    -
  [N].searchServDefine.branch.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.branch.tenant.createTime.year
    integer    -
  [N].searchServDefine.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.branch.tenant.description
    string    描述
  [N].searchServDefine.branch.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.branch.tenant.id
    integer    ID
  [N].searchServDefine.branch.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.branch.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.branch.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.branch.tenant.name
    string    名称
  [N].searchServDefine.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.branch.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.branch.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.branch.version
    string    大版本号
  [N].searchServDefine.checkOutTime.date
    integer    -
  [N].searchServDefine.checkOutTime.day
    integer    -
  [N].searchServDefine.checkOutTime.hours
    integer    -
  [N].searchServDefine.checkOutTime.minutes
    integer    -
  [N].searchServDefine.checkOutTime.month
    integer    -
  [N].searchServDefine.checkOutTime.nanos
    integer    -
  [N].searchServDefine.checkOutTime.seconds
    integer    -
  [N].searchServDefine.checkOutTime.time
    integer    -
  [N].searchServDefine.checkOutTime.timezoneOffset
    integer    -
  [N].searchServDefine.checkOutTime.year
    integer    -
  [N].searchServDefine.checkOutUserName
    string    检出人
  [N].searchServDefine.className
    string    类名
  [N].searchServDefine.createTime.date
    integer    -
  [N].searchServDefine.createTime.day
    integer    -
  [N].searchServDefine.createTime.hours
    integer    -
  [N].searchServDefine.createTime.minutes
    integer    -
  [N].searchServDefine.createTime.month
    integer    -
  [N].searchServDefine.createTime.nanos
    integer    -
  [N].searchServDefine.createTime.seconds
    integer    -
  [N].searchServDefine.createTime.time
    integer    -
  [N].searchServDefine.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.createTime.year
    integer    -
  [N].searchServDefine.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.description
    string    描述
  [N].searchServDefine.descriptionEn
    string    英文描述
  [N].searchServDefine.disableFlag
    boolean    失效标识
  [N].searchServDefine.dmentityVersion
    string    对应typedefinition中的entityversion
  [N].searchServDefine.dmentityVersionName
    string    实体名称
  [N].searchServDefine.esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  [N].searchServDefine.graphId
    string    关联图id
  [N].searchServDefine.id
    integer    ID
  [N].searchServDefine.iteration
    integer    迭代版本
  [N].searchServDefine.kiaguid
    string    KIA密级
  [N].searchServDefine.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lastUpdateTime.year
    integer    -
  [N].searchServDefine.latest
    boolean    最新有效
  [N].searchServDefine.latestIteration
    boolean    最新迭代
  [N].searchServDefine.latestVersion
    boolean    最新版本
  [N].searchServDefine.lifecycleState.businessCode
    string    编码
  [N].searchServDefine.lifecycleState.className
    string    类名
  [N].searchServDefine.lifecycleState.createTime.date
    integer    -
  [N].searchServDefine.lifecycleState.createTime.day
    integer    -
  [N].searchServDefine.lifecycleState.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.createTime.month
    integer    -
  [N].searchServDefine.lifecycleState.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.createTime.time
    integer    -
  [N].searchServDefine.lifecycleState.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.createTime.year
    integer    -
  [N].searchServDefine.lifecycleState.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.description
    string    中文描述
  [N].searchServDefine.lifecycleState.descriptionEn
    string    英文描述
  [N].searchServDefine.lifecycleState.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleState.extAttrMap
    object    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].className
    string    类名
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.date
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.day
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.month
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.time
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].createTime.year
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.extAttrs.[N].id
    integer    ID
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.extAttrs.[N].name
    string    名称
  [N].searchServDefine.lifecycleState.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleState.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleState.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.className
    string    类名
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.description
    string    描述
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.id
    integer    ID
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.name
    string    名称
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleState.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleState.extAttrs.[N].type
    string    类型
  [N].searchServDefine.lifecycleState.extAttrs.[N].value
    object    值
  [N].searchServDefine.lifecycleState.id
    integer    ID
  [N].searchServDefine.lifecycleState.internalName
    string    内部名称
  [N].searchServDefine.lifecycleState.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleState.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.name
    string    中文名称
  [N].searchServDefine.lifecycleState.nameEn
    string    英文名称
  [N].searchServDefine.lifecycleState.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleState.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleState.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleState.tenant.className
    string    类名
  [N].searchServDefine.lifecycleState.tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleState.tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleState.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleState.tenant.description
    string    描述
  [N].searchServDefine.lifecycleState.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleState.tenant.id
    integer    ID
  [N].searchServDefine.lifecycleState.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleState.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleState.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleState.tenant.name
    string    名称
  [N].searchServDefine.lifecycleState.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleState.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleState.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleState.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.branch.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.branch.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.branch.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.branch.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.branch.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.branch.tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.branch.tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.branch.tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.branch.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.branch.tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.branch.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.branch.tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.branch.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.branch.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.branch.version
    string    大版本号
  [N].searchServDefine.lifecycleTemplate.checkOutTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.checkOutUserName
    string    检出人
  [N].searchServDefine.lifecycleTemplate.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.descriptionEn
    string    英文描述
  [N].searchServDefine.lifecycleTemplate.extAttrMap
    object    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].className
    string    类名
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].name
    string    名称
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].type
    string    类型
  [N].searchServDefine.lifecycleTemplate.extAttrs.[N].value
    object    值
  [N].searchServDefine.lifecycleTemplate.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.iteration
    integer    迭代版本
  [N].searchServDefine.lifecycleTemplate.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.latest
    boolean    最新有效
  [N].searchServDefine.lifecycleTemplate.latestIteration
    boolean    最新迭代
  [N].searchServDefine.lifecycleTemplate.latestVersion
    boolean    最新版本
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].className
    string    类名
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].description
    string    描述
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].name
    string    名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].order
    integer    顺序
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.businessCode
    string    编码
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.description
    string    中文描述
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.name
    string    中文名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].template.clazz
    string    类名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].template.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.master.businessCode
    string    编码
  [N].searchServDefine.lifecycleTemplate.master.category
    string    分类
  [N].searchServDefine.lifecycleTemplate.master.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.master.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.master.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.disabledTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.enabledTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.master.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.master.nameEn
    string    英文名称
  [N].searchServDefine.lifecycleTemplate.master.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.master.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.master.tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.master.tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.master.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.master.tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.master.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.master.tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.master.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.master.tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.master.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.master.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.nameEn
    string    英文名称
  [N].searchServDefine.lifecycleTemplate.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.reserved.[N]
    array<object>    保留字段
  [N].searchServDefine.lifecycleTemplate.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.tenant.className
    string    类名
  [N].searchServDefine.lifecycleTemplate.tenant.code
    string    租户编码
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.createTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.lifecycleTemplate.tenant.description
    string    描述
  [N].searchServDefine.lifecycleTemplate.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.lifecycleTemplate.tenant.id
    integer    ID
  [N].searchServDefine.lifecycleTemplate.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.lifecycleTemplate.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.lifecycleTemplate.tenant.name
    string    名称
  [N].searchServDefine.lifecycleTemplate.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.lifecycleTemplate.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.lifecycleTemplate.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.lifecycleTemplate.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.lifecycleTemplate.version
    string    版本号
  [N].searchServDefine.lifecycleTemplate.versionCode
    integer    业务版本内码
  [N].searchServDefine.lifecycleTemplate.workingCopy
    boolean    是否已检出
  [N].searchServDefine.lifecycleTemplate.workingState.alias
    string    -
  [N].searchServDefine.lifecycleTemplate.workingState.cnName
    string    中文名称
  [N].searchServDefine.lifecycleTemplate.workingState.code
    string    编码
  [N].searchServDefine.lifecycleTemplate.workingState.enName
    string    英文名
  [N].searchServDefine.master.className
    string    类名
  [N].searchServDefine.master.createTime.date
    integer    -
  [N].searchServDefine.master.createTime.day
    integer    -
  [N].searchServDefine.master.createTime.hours
    integer    -
  [N].searchServDefine.master.createTime.minutes
    integer    -
  [N].searchServDefine.master.createTime.month
    integer    -
  [N].searchServDefine.master.createTime.nanos
    integer    -
  [N].searchServDefine.master.createTime.seconds
    integer    -
  [N].searchServDefine.master.createTime.time
    integer    -
  [N].searchServDefine.master.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.master.createTime.year
    integer    -
  [N].searchServDefine.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.master.id
    integer    ID
  [N].searchServDefine.master.lastUpdateTime.date
    integer    -
  [N].searchServDefine.master.lastUpdateTime.day
    integer    -
  [N].searchServDefine.master.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.master.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.master.lastUpdateTime.month
    integer    -
  [N].searchServDefine.master.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.master.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.master.lastUpdateTime.time
    integer    -
  [N].searchServDefine.master.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.master.lastUpdateTime.year
    integer    -
  [N].searchServDefine.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.master.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.master.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.master.servNumber
    string    服务编码
  [N].searchServDefine.master.tenant.className
    string    类名
  [N].searchServDefine.master.tenant.code
    string    租户编码
  [N].searchServDefine.master.tenant.createTime.date
    integer    -
  [N].searchServDefine.master.tenant.createTime.day
    integer    -
  [N].searchServDefine.master.tenant.createTime.hours
    integer    -
  [N].searchServDefine.master.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.master.tenant.createTime.month
    integer    -
  [N].searchServDefine.master.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.master.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.master.tenant.createTime.time
    integer    -
  [N].searchServDefine.master.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.master.tenant.createTime.year
    integer    -
  [N].searchServDefine.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.master.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.master.tenant.description
    string    描述
  [N].searchServDefine.master.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.master.tenant.id
    integer    ID
  [N].searchServDefine.master.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.master.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.master.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.master.tenant.name
    string    名称
  [N].searchServDefine.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.master.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.master.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.name
    string    名称
  [N].searchServDefine.nameEn
    string    英文名称
  [N].searchServDefine.needRefresh
    boolean    是否需要更新
  [N].searchServDefine.owner
    string    服务拥有者
  [N].searchServDefine.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.securityLevel
    string    安全密级
  [N].searchServDefine.step
    integer    链路的第几步
  [N].searchServDefine.tenant.className
    string    类名
  [N].searchServDefine.tenant.code
    string    租户编码
  [N].searchServDefine.tenant.createTime.date
    integer    -
  [N].searchServDefine.tenant.createTime.day
    integer    -
  [N].searchServDefine.tenant.createTime.hours
    integer    -
  [N].searchServDefine.tenant.createTime.minutes
    integer    -
  [N].searchServDefine.tenant.createTime.month
    integer    -
  [N].searchServDefine.tenant.createTime.nanos
    integer    -
  [N].searchServDefine.tenant.createTime.seconds
    integer    -
  [N].searchServDefine.tenant.createTime.time
    integer    -
  [N].searchServDefine.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefine.tenant.createTime.year
    integer    -
  [N].searchServDefine.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefine.tenant.description
    string    描述
  [N].searchServDefine.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefine.tenant.id
    integer    ID
  [N].searchServDefine.tenant.kiaguid
    string    KIA密级
  [N].searchServDefine.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefine.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefine.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefine.tenant.name
    string    名称
  [N].searchServDefine.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefine.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefine.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefine.tenant.securityLevel
    string    安全密级
  [N].searchServDefine.version
    string    版本号
  [N].searchServDefine.versionCode
    integer    业务版本内码
  [N].searchServDefine.workingCopy
    boolean    是否已检出
  [N].searchServDefine.workingState.alias
    string    -
  [N].searchServDefine.workingState.cnName
    string    中文名称
  [N].searchServDefine.workingState.code
    string    编码
  [N].searchServDefine.workingState.enName
    string    英文名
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
    "apicenterInfoId": "string",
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
    "loadDataSql": "string",
    "modifier": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "relationPath": "string",
    "scriptBody": "string",
    "searchServDefine": {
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
      "lifecycleTemplate": {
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
        "servNumber": "string",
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
      "needRefresh": false,
      "owner": "string",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "securityLevel": "string",
      "step": 0,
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
