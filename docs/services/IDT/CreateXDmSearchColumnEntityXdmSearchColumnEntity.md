# CreateXDmSearchColumnEntityXdmSearchColumnEntity

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchColumnEntity/create`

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
  --params.attrDesc
    optional    string    body    字段属性描述
  --params.attrName
    optional    string    body    模型属性名称
  --params.attrType.cnName
    optional    string    body    -
  --params.attrType.code
    optional    string    body    -
  --params.attrType.enName
    optional    string    body    -
  --params.createTime.date
    optional    integer    body    -
  --params.createTime.hours
    optional    integer    body    -
  --params.createTime.minutes
    optional    integer    body    -
  --params.createTime.month
    optional    integer    body    -
  --params.createTime.nanos
    optional    integer    body    -
  --params.createTime.seconds
    optional    integer    body    -
  --params.createTime.time
    optional    integer    body    -
  --params.createTime.year
    optional    integer    body    -
  --params.creator
    optional    string    body    创建者
  --params.datamodelVersionId
    optional    string    body    数据模型版本id
  --params.description
    optional    string    body    注释
  --params.displayUsage
    optional    boolean    body    是否用于展示
  --params.dmVersionName
    optional    string    body    数据模型/关系实体名称
  --params.holderType.cnName
    optional    string    body    -
  --params.holderType.code
    optional    string    body    -
  --params.holderType.enName
    optional    string    body    -
  --params.id
    optional    integer    body    ID
  --params.indexName
    optional    string    body    索引字段名称
  --params.indexType.cnName
    optional    string    body    -
  --params.indexType.code
    optional    string    body    -
  --params.indexType.enName
    optional    string    body    -
  --params.isExtendAttr
    optional    boolean    body    是否扩展属性
  --params.kiaguid
    optional    string    body    关键信息资产ID
  --params.lastUpdateTime.date
    optional    integer    body    -
  --params.lastUpdateTime.hours
    optional    integer    body    -
  --params.lastUpdateTime.minutes
    optional    integer    body    -
  --params.lastUpdateTime.month
    optional    integer    body    -
  --params.lastUpdateTime.nanos
    optional    integer    body    -
  --params.lastUpdateTime.seconds
    optional    integer    body    -
  --params.lastUpdateTime.time
    optional    integer    body    -
  --params.lastUpdateTime.year
    optional    integer    body    -
  --params.matchType.cnName
    optional    string    body    -
  --params.matchType.code
    optional    string    body    -
  --params.matchType.enName
    optional    string    body    -
  --params.modifier
    optional    string    body    修改人
  --params.name
    optional    string    body    名称
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.searchServDefineVersion.clazz
    optional    string    body    类名称
  --params.searchServDefineVersion.id
    optional    integer    body    ID
  --params.searchUsage
    optional    boolean    body    是否用于搜索
  --params.securityLevel
    optional    string    body    安全级别
  --params.segMothod.[N].cnName
    optional    string    body    -
  --params.segMothod.[N].code
    optional    string    body    -
  --params.segMothod.[N].enName
    optional    string    body    -
  --params.segOption.cnName
    optional    string    body    -
  --params.segOption.code
    optional    string    body    -
  --params.segOption.enName
    optional    string    body    -
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
  --params.treeId
    optional    string    body    祖先节点到当前节点的链路标识
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT CreateXDmSearchColumnEntityXdmSearchColumnEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateXDmSearchColumnEntityXdmSearchColumnEntity --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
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
      "tenant": {
        "clazz": "string",
        "id": 0
      },
      "treeId": "string"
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
hcloud IDT CreateXDmSearchColumnEntityXdmSearchColumnEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attrDesc
    string    字段属性描述
  attrName
    string    模型属性名称
  attrType.alias
    string    -
  attrType.cnName
    string    -
  attrType.code
    string    -
  attrType.enName
    string    -
  className
    string    类名
  createTime.date
    integer    -
  createTime.day
    integer    -
  createTime.hours
    integer    -
  createTime.minutes
    integer    -
  createTime.month
    integer    -
  createTime.nanos
    integer    -
  createTime.seconds
    integer    -
  createTime.time
    integer    -
  createTime.timezoneOffset
    integer    -
  createTime.year
    integer    -
  creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  datamodelVersionId
    string    数据模型版本id
  description
    string    描述
  displayUsage
    boolean    是否用于展示
  dmVersionName
    string    数据模型/关系实体名称
  holderType.alias
    string    -
  holderType.cnName
    string    -
  holderType.code
    string    -
  holderType.enName
    string    -
  id
    integer    ID
  indexName
    string    索引字段名称
  indexType.alias
    string    -
  indexType.cnName
    string    -
  indexType.code
    string    -
  indexType.enName
    string    -
  isExtendAttr
    boolean    是否扩展属性
  kiaguid
    string    KIA密级
  lastUpdateTime.date
    integer    -
  lastUpdateTime.day
    integer    -
  lastUpdateTime.hours
    integer    -
  lastUpdateTime.minutes
    integer    -
  lastUpdateTime.month
    integer    -
  lastUpdateTime.nanos
    integer    -
  lastUpdateTime.seconds
    integer    -
  lastUpdateTime.time
    integer    -
  lastUpdateTime.timezoneOffset
    integer    -
  lastUpdateTime.year
    integer    -
  matchType.alias
    string    -
  matchType.cnName
    string    -
  matchType.code
    string    -
  matchType.enName
    string    -
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.branch.className
    string    类名
  searchServDefineVersion.branch.createTime.date
    integer    -
  searchServDefineVersion.branch.createTime.day
    integer    -
  searchServDefineVersion.branch.createTime.hours
    integer    -
  searchServDefineVersion.branch.createTime.minutes
    integer    -
  searchServDefineVersion.branch.createTime.month
    integer    -
  searchServDefineVersion.branch.createTime.nanos
    integer    -
  searchServDefineVersion.branch.createTime.seconds
    integer    -
  searchServDefineVersion.branch.createTime.time
    integer    -
  searchServDefineVersion.branch.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.branch.createTime.year
    integer    -
  searchServDefineVersion.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.branch.id
    integer    ID
  searchServDefineVersion.branch.lastUpdateTime.date
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.day
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.month
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.time
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.branch.lastUpdateTime.year
    integer    -
  searchServDefineVersion.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.branch.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.branch.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.branch.tenant.className
    string    类名
  searchServDefineVersion.branch.tenant.code
    string    租户编码
  searchServDefineVersion.branch.tenant.createTime.date
    integer    -
  searchServDefineVersion.branch.tenant.createTime.day
    integer    -
  searchServDefineVersion.branch.tenant.createTime.hours
    integer    -
  searchServDefineVersion.branch.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.branch.tenant.createTime.month
    integer    -
  searchServDefineVersion.branch.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.branch.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.branch.tenant.createTime.time
    integer    -
  searchServDefineVersion.branch.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.branch.tenant.createTime.year
    integer    -
  searchServDefineVersion.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.branch.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.branch.tenant.description
    string    描述
  searchServDefineVersion.branch.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.branch.tenant.id
    integer    ID
  searchServDefineVersion.branch.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.branch.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.branch.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.branch.tenant.name
    string    名称
  searchServDefineVersion.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.branch.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.branch.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.branch.version
    string    大版本号
  searchServDefineVersion.checkOutTime.date
    integer    -
  searchServDefineVersion.checkOutTime.day
    integer    -
  searchServDefineVersion.checkOutTime.hours
    integer    -
  searchServDefineVersion.checkOutTime.minutes
    integer    -
  searchServDefineVersion.checkOutTime.month
    integer    -
  searchServDefineVersion.checkOutTime.nanos
    integer    -
  searchServDefineVersion.checkOutTime.seconds
    integer    -
  searchServDefineVersion.checkOutTime.time
    integer    -
  searchServDefineVersion.checkOutTime.timezoneOffset
    integer    -
  searchServDefineVersion.checkOutTime.year
    integer    -
  searchServDefineVersion.checkOutUserName
    string    检出人
  searchServDefineVersion.className
    string    类名
  searchServDefineVersion.createTime.date
    integer    -
  searchServDefineVersion.createTime.day
    integer    -
  searchServDefineVersion.createTime.hours
    integer    -
  searchServDefineVersion.createTime.minutes
    integer    -
  searchServDefineVersion.createTime.month
    integer    -
  searchServDefineVersion.createTime.nanos
    integer    -
  searchServDefineVersion.createTime.seconds
    integer    -
  searchServDefineVersion.createTime.time
    integer    -
  searchServDefineVersion.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.createTime.year
    integer    -
  searchServDefineVersion.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.description
    string    描述
  searchServDefineVersion.descriptionEn
    string    英文描述
  searchServDefineVersion.disableFlag
    boolean    失效标识
  searchServDefineVersion.dmentityVersion
    string    对应typedefinition中的entityversion
  searchServDefineVersion.dmentityVersionName
    string    实体名称
  searchServDefineVersion.esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  searchServDefineVersion.graphId
    string    关联图id
  searchServDefineVersion.id
    integer    ID
  searchServDefineVersion.iteration
    integer    迭代版本
  searchServDefineVersion.kiaguid
    string    KIA密级
  searchServDefineVersion.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lastUpdateTime.year
    integer    -
  searchServDefineVersion.latest
    boolean    最新有效
  searchServDefineVersion.latestIteration
    boolean    最新迭代
  searchServDefineVersion.latestVersion
    boolean    最新版本
  searchServDefineVersion.lifecycleState.businessCode
    string    编码
  searchServDefineVersion.lifecycleState.className
    string    类名
  searchServDefineVersion.lifecycleState.createTime.date
    integer    -
  searchServDefineVersion.lifecycleState.createTime.day
    integer    -
  searchServDefineVersion.lifecycleState.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.createTime.month
    integer    -
  searchServDefineVersion.lifecycleState.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.createTime.time
    integer    -
  searchServDefineVersion.lifecycleState.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.createTime.year
    integer    -
  searchServDefineVersion.lifecycleState.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.description
    string    中文描述
  searchServDefineVersion.lifecycleState.descriptionEn
    string    英文描述
  searchServDefineVersion.lifecycleState.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleState.extAttrMap
    object    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].className
    string    类名
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.date
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.day
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.month
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.time
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].createTime.year
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.extAttrs.[N].id
    integer    ID
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.extAttrs.[N].name
    string    名称
  searchServDefineVersion.lifecycleState.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleState.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleState.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.className
    string    类名
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.description
    string    描述
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.id
    integer    ID
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.name
    string    名称
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleState.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleState.extAttrs.[N].type
    string    类型
  searchServDefineVersion.lifecycleState.extAttrs.[N].value
    object    值
  searchServDefineVersion.lifecycleState.id
    integer    ID
  searchServDefineVersion.lifecycleState.internalName
    string    内部名称
  searchServDefineVersion.lifecycleState.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleState.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.name
    string    中文名称
  searchServDefineVersion.lifecycleState.nameEn
    string    英文名称
  searchServDefineVersion.lifecycleState.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleState.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleState.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleState.tenant.className
    string    类名
  searchServDefineVersion.lifecycleState.tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleState.tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleState.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleState.tenant.description
    string    描述
  searchServDefineVersion.lifecycleState.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleState.tenant.id
    integer    ID
  searchServDefineVersion.lifecycleState.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleState.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleState.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleState.tenant.name
    string    名称
  searchServDefineVersion.lifecycleState.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleState.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleState.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleState.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.branch.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.branch.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.branch.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.branch.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.branch.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.branch.tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.branch.tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.branch.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.branch.tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.branch.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.branch.tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.branch.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.branch.tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.branch.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.branch.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.branch.version
    string    大版本号
  searchServDefineVersion.lifecycleTemplate.checkOutTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.checkOutUserName
    string    检出人
  searchServDefineVersion.lifecycleTemplate.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.descriptionEn
    string    英文描述
  searchServDefineVersion.lifecycleTemplate.extAttrMap
    object    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].className
    string    类名
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].name
    string    名称
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].type
    string    类型
  searchServDefineVersion.lifecycleTemplate.extAttrs.[N].value
    object    值
  searchServDefineVersion.lifecycleTemplate.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.iteration
    integer    迭代版本
  searchServDefineVersion.lifecycleTemplate.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.latest
    boolean    最新有效
  searchServDefineVersion.lifecycleTemplate.latestIteration
    boolean    最新迭代
  searchServDefineVersion.lifecycleTemplate.latestVersion
    boolean    最新版本
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].className
    string    类名
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].description
    string    描述
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].name
    string    名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].order
    integer    顺序
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.businessCode
    string    编码
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.description
    string    中文描述
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.name
    string    中文名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].template.clazz
    string    类名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].template.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.master.businessCode
    string    编码
  searchServDefineVersion.lifecycleTemplate.master.category
    string    分类
  searchServDefineVersion.lifecycleTemplate.master.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.master.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.master.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.disabledTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.enabledTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.master.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.master.nameEn
    string    英文名称
  searchServDefineVersion.lifecycleTemplate.master.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.master.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.master.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.master.tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.master.tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.master.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.master.tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.master.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.master.tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.master.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.master.tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.master.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.master.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.nameEn
    string    英文名称
  searchServDefineVersion.lifecycleTemplate.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.reserved.[N]
    array<object>    保留字段
  searchServDefineVersion.lifecycleTemplate.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.tenant.className
    string    类名
  searchServDefineVersion.lifecycleTemplate.tenant.code
    string    租户编码
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.createTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.lifecycleTemplate.tenant.description
    string    描述
  searchServDefineVersion.lifecycleTemplate.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.lifecycleTemplate.tenant.id
    integer    ID
  searchServDefineVersion.lifecycleTemplate.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.lifecycleTemplate.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.lifecycleTemplate.tenant.name
    string    名称
  searchServDefineVersion.lifecycleTemplate.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.lifecycleTemplate.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.lifecycleTemplate.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.lifecycleTemplate.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.lifecycleTemplate.version
    string    版本号
  searchServDefineVersion.lifecycleTemplate.versionCode
    integer    业务版本内码
  searchServDefineVersion.lifecycleTemplate.workingCopy
    boolean    是否已检出
  searchServDefineVersion.lifecycleTemplate.workingState.alias
    string    -
  searchServDefineVersion.lifecycleTemplate.workingState.cnName
    string    中文名称
  searchServDefineVersion.lifecycleTemplate.workingState.code
    string    编码
  searchServDefineVersion.lifecycleTemplate.workingState.enName
    string    英文名
  searchServDefineVersion.master.className
    string    类名
  searchServDefineVersion.master.createTime.date
    integer    -
  searchServDefineVersion.master.createTime.day
    integer    -
  searchServDefineVersion.master.createTime.hours
    integer    -
  searchServDefineVersion.master.createTime.minutes
    integer    -
  searchServDefineVersion.master.createTime.month
    integer    -
  searchServDefineVersion.master.createTime.nanos
    integer    -
  searchServDefineVersion.master.createTime.seconds
    integer    -
  searchServDefineVersion.master.createTime.time
    integer    -
  searchServDefineVersion.master.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.master.createTime.year
    integer    -
  searchServDefineVersion.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.master.id
    integer    ID
  searchServDefineVersion.master.lastUpdateTime.date
    integer    -
  searchServDefineVersion.master.lastUpdateTime.day
    integer    -
  searchServDefineVersion.master.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.master.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.master.lastUpdateTime.month
    integer    -
  searchServDefineVersion.master.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.master.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.master.lastUpdateTime.time
    integer    -
  searchServDefineVersion.master.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.master.lastUpdateTime.year
    integer    -
  searchServDefineVersion.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.master.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.master.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.master.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.master.servNumber
    string    服务编码
  searchServDefineVersion.master.tenant.className
    string    类名
  searchServDefineVersion.master.tenant.code
    string    租户编码
  searchServDefineVersion.master.tenant.createTime.date
    integer    -
  searchServDefineVersion.master.tenant.createTime.day
    integer    -
  searchServDefineVersion.master.tenant.createTime.hours
    integer    -
  searchServDefineVersion.master.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.master.tenant.createTime.month
    integer    -
  searchServDefineVersion.master.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.master.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.master.tenant.createTime.time
    integer    -
  searchServDefineVersion.master.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.master.tenant.createTime.year
    integer    -
  searchServDefineVersion.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.master.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.master.tenant.description
    string    描述
  searchServDefineVersion.master.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.master.tenant.id
    integer    ID
  searchServDefineVersion.master.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.master.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.master.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.master.tenant.name
    string    名称
  searchServDefineVersion.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.master.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.master.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.name
    string    名称
  searchServDefineVersion.nameEn
    string    英文名称
  searchServDefineVersion.needRefresh
    boolean    是否需要更新
  searchServDefineVersion.owner
    string    服务拥有者
  searchServDefineVersion.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.securityLevel
    string    安全密级
  searchServDefineVersion.step
    integer    链路的第几步
  searchServDefineVersion.tenant.className
    string    类名
  searchServDefineVersion.tenant.code
    string    租户编码
  searchServDefineVersion.tenant.createTime.date
    integer    -
  searchServDefineVersion.tenant.createTime.day
    integer    -
  searchServDefineVersion.tenant.createTime.hours
    integer    -
  searchServDefineVersion.tenant.createTime.minutes
    integer    -
  searchServDefineVersion.tenant.createTime.month
    integer    -
  searchServDefineVersion.tenant.createTime.nanos
    integer    -
  searchServDefineVersion.tenant.createTime.seconds
    integer    -
  searchServDefineVersion.tenant.createTime.time
    integer    -
  searchServDefineVersion.tenant.createTime.timezoneOffset
    integer    -
  searchServDefineVersion.tenant.createTime.year
    integer    -
  searchServDefineVersion.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefineVersion.tenant.description
    string    描述
  searchServDefineVersion.tenant.disableFlag
    boolean    失效标识
  searchServDefineVersion.tenant.id
    integer    ID
  searchServDefineVersion.tenant.kiaguid
    string    KIA密级
  searchServDefineVersion.tenant.lastUpdateTime.date
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.day
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.hours
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.month
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.time
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefineVersion.tenant.lastUpdateTime.year
    integer    -
  searchServDefineVersion.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefineVersion.tenant.name
    string    名称
  searchServDefineVersion.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefineVersion.tenant.rdmExtensionType
    string    扩展类型
  searchServDefineVersion.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefineVersion.tenant.securityLevel
    string    安全密级
  searchServDefineVersion.version
    string    版本号
  searchServDefineVersion.versionCode
    integer    业务版本内码
  searchServDefineVersion.workingCopy
    boolean    是否已检出
  searchServDefineVersion.workingState.alias
    string    -
  searchServDefineVersion.workingState.cnName
    string    中文名称
  searchServDefineVersion.workingState.code
    string    编码
  searchServDefineVersion.workingState.enName
    string    英文名
  searchUsage
    boolean    是否用于搜索
  securityLevel
    string    安全密级
  segMothod.[N].alias
    string    -
  segMothod.[N].cnName
    string    -
  segMothod.[N].code
    string    -
  segMothod.[N].enName
    string    -
  segOption.alias
    string    -
  segOption.cnName
    string    -
  segOption.code
    string    -
  segOption.enName
    string    -
  tenant.className
    string    类名
  tenant.code
    string    租户编码
  tenant.createTime.date
    integer    -
  tenant.createTime.day
    integer    -
  tenant.createTime.hours
    integer    -
  tenant.createTime.minutes
    integer    -
  tenant.createTime.month
    integer    -
  tenant.createTime.nanos
    integer    -
  tenant.createTime.seconds
    integer    -
  tenant.createTime.time
    integer    -
  tenant.createTime.timezoneOffset
    integer    -
  tenant.createTime.year
    integer    -
  tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  tenant.dataSource
    string    租户使用的数据源名称
  tenant.description
    string    描述
  tenant.disableFlag
    boolean    失效标识
  tenant.id
    integer    ID
  tenant.kiaguid
    string    KIA密级
  tenant.lastUpdateTime.date
    integer    -
  tenant.lastUpdateTime.day
    integer    -
  tenant.lastUpdateTime.hours
    integer    -
  tenant.lastUpdateTime.minutes
    integer    -
  tenant.lastUpdateTime.month
    integer    -
  tenant.lastUpdateTime.nanos
    integer    -
  tenant.lastUpdateTime.seconds
    integer    -
  tenant.lastUpdateTime.time
    integer    -
  tenant.lastUpdateTime.timezoneOffset
    integer    -
  tenant.lastUpdateTime.year
    integer    -
  tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  tenant.name
    string    名称
  tenant.rdmDeleteFlag
    integer    是否删除标识
  tenant.rdmExtensionType
    string    扩展类型
  tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  tenant.securityLevel
    string    安全密级
  treeId
    string    祖先节点到当前节点的链路标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
