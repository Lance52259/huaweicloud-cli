# UpdateByConditionXdmSearchColumnEntity

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchColumnEntity/updateByCondition`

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
  --params.updateDTO.attrDesc
    optional    string    body    字段属性描述
  --params.updateDTO.attrName
    optional    string    body    模型属性名称
  --params.updateDTO.attrType.cnName
    optional    string    body    -
  --params.updateDTO.attrType.code
    optional    string    body    -
  --params.updateDTO.attrType.enName
    optional    string    body    -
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
  --params.updateDTO.datamodelVersionId
    optional    string    body    数据模型版本id
  --params.updateDTO.description
    optional    string    body    描述
  --params.updateDTO.displayUsage
    optional    boolean    body    是否用于展示
  --params.updateDTO.dmVersionName
    optional    string    body    数据模型/关系实体名称
  --params.updateDTO.holderType.cnName
    optional    string    body    -
  --params.updateDTO.holderType.code
    optional    string    body    -
  --params.updateDTO.holderType.enName
    optional    string    body    -
  --params.updateDTO.id
    optional    integer    body    ID
  --params.updateDTO.indexName
    optional    string    body    索引字段名称
  --params.updateDTO.indexType.cnName
    optional    string    body    -
  --params.updateDTO.indexType.code
    optional    string    body    -
  --params.updateDTO.indexType.enName
    optional    string    body    -
  --params.updateDTO.isExtendAttr
    optional    boolean    body    是否扩展属性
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
  --params.updateDTO.matchType.cnName
    optional    string    body    -
  --params.updateDTO.matchType.code
    optional    string    body    -
  --params.updateDTO.matchType.enName
    optional    string    body    -
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.name
    optional    string    body    名称
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
  --params.updateDTO.searchServDefineVersion.clazz
    optional    string    body    类名称
  --params.updateDTO.searchServDefineVersion.id
    optional    integer    body    ID
  --params.updateDTO.searchUsage
    optional    boolean    body    是否用于搜索
  --params.updateDTO.securityLevel
    optional    string    body    安全级别
  --params.updateDTO.segMothod.[N].cnName
    optional    string    body    -
  --params.updateDTO.segMothod.[N].code
    optional    string    body    -
  --params.updateDTO.segMothod.[N].enName
    optional    string    body    -
  --params.updateDTO.segOption.cnName
    optional    string    body    -
  --params.updateDTO.segOption.code
    optional    string    body    -
  --params.updateDTO.segOption.enName
    optional    string    body    -
  --params.updateDTO.treeId
    optional    string    body    祖先节点到当前节点的链路标识
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionXdmSearchColumnEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionXdmSearchColumnEntity --skeleton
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
        "attrDesc": "string",
        "attrName": "string",
        "attrType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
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
        "datamodelVersionId": "string",
        "description": "string",
        "displayUsage": false,
        "dmVersionName": "string",
        "holderType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "id": 0,
        "indexName": "string",
        "indexType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "isExtendAttr": false,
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
        "matchType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "modifier": "string",
        "name": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "searchServDefineVersion": {
          "clazz": "string",
          "id": 0
        },
        "searchUsage": false,
        "securityLevel": "string",
        "segMothod": [
          {
            "cnName": "string",
            "code": "string",
            "enName": "string"
          }
        ],
        "segOption": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "treeId": "string"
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
hcloud IDT UpdateByConditionXdmSearchColumnEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].attrDesc
    string    字段属性描述
  [N].attrName
    string    模型属性名称
  [N].attrType.alias
    string    -
  [N].attrType.cnName
    string    -
  [N].attrType.code
    string    -
  [N].attrType.enName
    string    -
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
  [N].datamodelVersionId
    string    数据模型版本id
  [N].description
    string    描述
  [N].displayUsage
    boolean    是否用于展示
  [N].dmVersionName
    string    数据模型/关系实体名称
  [N].holderType.alias
    string    -
  [N].holderType.cnName
    string    -
  [N].holderType.code
    string    -
  [N].holderType.enName
    string    -
  [N].id
    integer    ID
  [N].indexName
    string    索引字段名称
  [N].indexType.alias
    string    -
  [N].indexType.cnName
    string    -
  [N].indexType.code
    string    -
  [N].indexType.enName
    string    -
  [N].isExtendAttr
    boolean    是否扩展属性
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
  [N].matchType.alias
    string    -
  [N].matchType.cnName
    string    -
  [N].matchType.code
    string    -
  [N].matchType.enName
    string    -
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.branch.className
    string    类名
  [N].searchServDefineVersion.branch.createTime.date
    integer    -
  [N].searchServDefineVersion.branch.createTime.day
    integer    -
  [N].searchServDefineVersion.branch.createTime.hours
    integer    -
  [N].searchServDefineVersion.branch.createTime.minutes
    integer    -
  [N].searchServDefineVersion.branch.createTime.month
    integer    -
  [N].searchServDefineVersion.branch.createTime.nanos
    integer    -
  [N].searchServDefineVersion.branch.createTime.seconds
    integer    -
  [N].searchServDefineVersion.branch.createTime.time
    integer    -
  [N].searchServDefineVersion.branch.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.branch.createTime.year
    integer    -
  [N].searchServDefineVersion.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.branch.id
    integer    ID
  [N].searchServDefineVersion.branch.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.branch.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.branch.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.branch.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.branch.tenant.className
    string    类名
  [N].searchServDefineVersion.branch.tenant.code
    string    租户编码
  [N].searchServDefineVersion.branch.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.branch.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.branch.tenant.description
    string    描述
  [N].searchServDefineVersion.branch.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.branch.tenant.id
    integer    ID
  [N].searchServDefineVersion.branch.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.branch.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.branch.tenant.name
    string    名称
  [N].searchServDefineVersion.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.branch.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.branch.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.branch.version
    string    大版本号
  [N].searchServDefineVersion.checkOutTime.date
    integer    -
  [N].searchServDefineVersion.checkOutTime.day
    integer    -
  [N].searchServDefineVersion.checkOutTime.hours
    integer    -
  [N].searchServDefineVersion.checkOutTime.minutes
    integer    -
  [N].searchServDefineVersion.checkOutTime.month
    integer    -
  [N].searchServDefineVersion.checkOutTime.nanos
    integer    -
  [N].searchServDefineVersion.checkOutTime.seconds
    integer    -
  [N].searchServDefineVersion.checkOutTime.time
    integer    -
  [N].searchServDefineVersion.checkOutTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.checkOutTime.year
    integer    -
  [N].searchServDefineVersion.checkOutUserName
    string    检出人
  [N].searchServDefineVersion.className
    string    类名
  [N].searchServDefineVersion.createTime.date
    integer    -
  [N].searchServDefineVersion.createTime.day
    integer    -
  [N].searchServDefineVersion.createTime.hours
    integer    -
  [N].searchServDefineVersion.createTime.minutes
    integer    -
  [N].searchServDefineVersion.createTime.month
    integer    -
  [N].searchServDefineVersion.createTime.nanos
    integer    -
  [N].searchServDefineVersion.createTime.seconds
    integer    -
  [N].searchServDefineVersion.createTime.time
    integer    -
  [N].searchServDefineVersion.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.createTime.year
    integer    -
  [N].searchServDefineVersion.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.description
    string    描述
  [N].searchServDefineVersion.descriptionEn
    string    英文描述
  [N].searchServDefineVersion.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.dmentityVersion
    string    对应typedefinition中的entityversion
  [N].searchServDefineVersion.dmentityVersionName
    string    实体名称
  [N].searchServDefineVersion.esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  [N].searchServDefineVersion.graphId
    string    关联图id
  [N].searchServDefineVersion.id
    integer    ID
  [N].searchServDefineVersion.iteration
    integer    迭代版本
  [N].searchServDefineVersion.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.latest
    boolean    最新有效
  [N].searchServDefineVersion.latestIteration
    boolean    最新迭代
  [N].searchServDefineVersion.latestVersion
    boolean    最新版本
  [N].searchServDefineVersion.lifecycleState.businessCode
    string    编码
  [N].searchServDefineVersion.lifecycleState.className
    string    类名
  [N].searchServDefineVersion.lifecycleState.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.description
    string    中文描述
  [N].searchServDefineVersion.lifecycleState.descriptionEn
    string    英文描述
  [N].searchServDefineVersion.lifecycleState.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleState.extAttrMap
    object    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].className
    string    类名
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].id
    integer    ID
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].name
    string    名称
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].type
    string    类型
  [N].searchServDefineVersion.lifecycleState.extAttrs.[N].value
    object    值
  [N].searchServDefineVersion.lifecycleState.id
    integer    ID
  [N].searchServDefineVersion.lifecycleState.internalName
    string    内部名称
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.name
    string    中文名称
  [N].searchServDefineVersion.lifecycleState.nameEn
    string    英文名称
  [N].searchServDefineVersion.lifecycleState.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleState.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleState.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleState.tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleState.tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleState.tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleState.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleState.tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleState.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleState.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleState.tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleState.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleState.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleState.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleState.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.branch.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.branch.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.branch.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.branch.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.branch.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.branch.version
    string    大版本号
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.checkOutUserName
    string    检出人
  [N].searchServDefineVersion.lifecycleTemplate.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.descriptionEn
    string    英文描述
  [N].searchServDefineVersion.lifecycleTemplate.extAttrMap
    object    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].type
    string    类型
  [N].searchServDefineVersion.lifecycleTemplate.extAttrs.[N].value
    object    值
  [N].searchServDefineVersion.lifecycleTemplate.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.iteration
    integer    迭代版本
  [N].searchServDefineVersion.lifecycleTemplate.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.latest
    boolean    最新有效
  [N].searchServDefineVersion.lifecycleTemplate.latestIteration
    boolean    最新迭代
  [N].searchServDefineVersion.lifecycleTemplate.latestVersion
    boolean    最新版本
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].order
    integer    顺序
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.businessCode
    string    编码
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.description
    string    中文描述
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.name
    string    中文名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].template.clazz
    string    类名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].template.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.master.businessCode
    string    编码
  [N].searchServDefineVersion.lifecycleTemplate.master.category
    string    分类
  [N].searchServDefineVersion.lifecycleTemplate.master.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.master.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.disabledTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.enabledTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.master.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.master.nameEn
    string    英文名称
  [N].searchServDefineVersion.lifecycleTemplate.master.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.master.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.master.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.nameEn
    string    英文名称
  [N].searchServDefineVersion.lifecycleTemplate.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.reserved.[N]
    array<object>    保留字段
  [N].searchServDefineVersion.lifecycleTemplate.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.tenant.className
    string    类名
  [N].searchServDefineVersion.lifecycleTemplate.tenant.code
    string    租户编码
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.lifecycleTemplate.tenant.description
    string    描述
  [N].searchServDefineVersion.lifecycleTemplate.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.lifecycleTemplate.tenant.id
    integer    ID
  [N].searchServDefineVersion.lifecycleTemplate.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.lifecycleTemplate.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.lifecycleTemplate.tenant.name
    string    名称
  [N].searchServDefineVersion.lifecycleTemplate.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.lifecycleTemplate.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.lifecycleTemplate.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.lifecycleTemplate.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.lifecycleTemplate.version
    string    版本号
  [N].searchServDefineVersion.lifecycleTemplate.versionCode
    integer    业务版本内码
  [N].searchServDefineVersion.lifecycleTemplate.workingCopy
    boolean    是否已检出
  [N].searchServDefineVersion.lifecycleTemplate.workingState.alias
    string    -
  [N].searchServDefineVersion.lifecycleTemplate.workingState.cnName
    string    中文名称
  [N].searchServDefineVersion.lifecycleTemplate.workingState.code
    string    编码
  [N].searchServDefineVersion.lifecycleTemplate.workingState.enName
    string    英文名
  [N].searchServDefineVersion.master.className
    string    类名
  [N].searchServDefineVersion.master.createTime.date
    integer    -
  [N].searchServDefineVersion.master.createTime.day
    integer    -
  [N].searchServDefineVersion.master.createTime.hours
    integer    -
  [N].searchServDefineVersion.master.createTime.minutes
    integer    -
  [N].searchServDefineVersion.master.createTime.month
    integer    -
  [N].searchServDefineVersion.master.createTime.nanos
    integer    -
  [N].searchServDefineVersion.master.createTime.seconds
    integer    -
  [N].searchServDefineVersion.master.createTime.time
    integer    -
  [N].searchServDefineVersion.master.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.master.createTime.year
    integer    -
  [N].searchServDefineVersion.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.master.id
    integer    ID
  [N].searchServDefineVersion.master.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.master.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.master.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.master.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.master.servNumber
    string    服务编码
  [N].searchServDefineVersion.master.tenant.className
    string    类名
  [N].searchServDefineVersion.master.tenant.code
    string    租户编码
  [N].searchServDefineVersion.master.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.master.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.master.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.master.tenant.description
    string    描述
  [N].searchServDefineVersion.master.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.master.tenant.id
    integer    ID
  [N].searchServDefineVersion.master.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.master.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.master.tenant.name
    string    名称
  [N].searchServDefineVersion.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.master.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.master.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.name
    string    名称
  [N].searchServDefineVersion.nameEn
    string    英文名称
  [N].searchServDefineVersion.needRefresh
    boolean    是否需要更新
  [N].searchServDefineVersion.owner
    string    服务拥有者
  [N].searchServDefineVersion.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.securityLevel
    string    安全密级
  [N].searchServDefineVersion.step
    integer    链路的第几步
  [N].searchServDefineVersion.tenant.className
    string    类名
  [N].searchServDefineVersion.tenant.code
    string    租户编码
  [N].searchServDefineVersion.tenant.createTime.date
    integer    -
  [N].searchServDefineVersion.tenant.createTime.day
    integer    -
  [N].searchServDefineVersion.tenant.createTime.hours
    integer    -
  [N].searchServDefineVersion.tenant.createTime.minutes
    integer    -
  [N].searchServDefineVersion.tenant.createTime.month
    integer    -
  [N].searchServDefineVersion.tenant.createTime.nanos
    integer    -
  [N].searchServDefineVersion.tenant.createTime.seconds
    integer    -
  [N].searchServDefineVersion.tenant.createTime.time
    integer    -
  [N].searchServDefineVersion.tenant.createTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.tenant.createTime.year
    integer    -
  [N].searchServDefineVersion.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.tenant.dataSource
    string    租户使用的数据源名称
  [N].searchServDefineVersion.tenant.description
    string    描述
  [N].searchServDefineVersion.tenant.disableFlag
    boolean    失效标识
  [N].searchServDefineVersion.tenant.id
    integer    ID
  [N].searchServDefineVersion.tenant.kiaguid
    string    KIA密级
  [N].searchServDefineVersion.tenant.lastUpdateTime.date
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.day
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.hours
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.minutes
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.month
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.nanos
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.seconds
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.time
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].searchServDefineVersion.tenant.lastUpdateTime.year
    integer    -
  [N].searchServDefineVersion.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].searchServDefineVersion.tenant.name
    string    名称
  [N].searchServDefineVersion.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].searchServDefineVersion.tenant.rdmExtensionType
    string    扩展类型
  [N].searchServDefineVersion.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].searchServDefineVersion.tenant.securityLevel
    string    安全密级
  [N].searchServDefineVersion.version
    string    版本号
  [N].searchServDefineVersion.versionCode
    integer    业务版本内码
  [N].searchServDefineVersion.workingCopy
    boolean    是否已检出
  [N].searchServDefineVersion.workingState.alias
    string    -
  [N].searchServDefineVersion.workingState.cnName
    string    中文名称
  [N].searchServDefineVersion.workingState.code
    string    编码
  [N].searchServDefineVersion.workingState.enName
    string    英文名
  [N].searchUsage
    boolean    是否用于搜索
  [N].securityLevel
    string    安全密级
  [N].segMothod.[N].alias
    string    -
  [N].segMothod.[N].cnName
    string    -
  [N].segMothod.[N].code
    string    -
  [N].segMothod.[N].enName
    string    -
  [N].segOption.alias
    string    -
  [N].segOption.cnName
    string    -
  [N].segOption.code
    string    -
  [N].segOption.enName
    string    -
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
  [N].treeId
    string    祖先节点到当前节点的链路标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "attrDesc": "string",
    "attrName": "string",
    "attrType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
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
    "datamodelVersionId": "string",
    "description": "string",
    "displayUsage": false,
    "dmVersionName": "string",
    "holderType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "id": 0,
    "indexName": "string",
    "indexType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "isExtendAttr": false,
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
    "matchType": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
    "modifier": "string",
    "name": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "searchServDefineVersion": {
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
    "searchUsage": false,
    "securityLevel": "string",
    "segMothod": [
      {
        "alias": "string",
        "cnName": "string",
        "code": "string",
        "enName": "string"
      }
    ],
    "segOption": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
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
    },
    "treeId": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
