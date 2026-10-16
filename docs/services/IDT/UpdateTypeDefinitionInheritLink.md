# UpdateTypeDefinitionInheritLink

update

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/TypeDefinitionInheritLink/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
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
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.id
    optional    integer    body    ID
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
  --params.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. 执行 `hcloud IDT UpdateTypeDefinitionInheritLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateTypeDefinitionInheritLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "createTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "creator": "value",
      "id": 1,
      "lastUpdateTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "modifier": "value",
      "needSetNullAttrs": [
        {}
      ],
      "rdmExtensionType": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT UpdateTypeDefinitionInheritLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  description
    string    实体描述
  id
    integer    ID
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
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    实体姓名
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  source.applicationNameEn
    string    所属应用英文名称
  source.className
    string    类名
  source.createTime.date
    integer    -
  source.createTime.day
    integer    -
  source.createTime.hours
    integer    -
  source.createTime.minutes
    integer    -
  source.createTime.month
    integer    -
  source.createTime.nanos
    integer    -
  source.createTime.seconds
    integer    -
  source.createTime.time
    integer    -
  source.createTime.timezoneOffset
    integer    -
  source.createTime.year
    integer    -
  source.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.curLifecycleTemplateAttached.[N]
    array<object>    当前绑定的生命周期模板信息
  source.description
    string    描述
  source.descriptionEn
    string    英文描述
  source.designDefaultUnit.[N]
    array<object>    设计态默认单位
  source.displayFlag
    boolean    是否实例界面展示
  source.entityClass
    string    实体类定义
  source.entityNumber
    string    编码
  source.entityRunningVersion
    string    实体在租户环境运行中的版本
  source.entityType
    string    模型业务类型
  source.entityVersion
    string    实体大版本
  source.exaShared
    boolean    扩展属性存储类型：true-共享，false-独享
  source.extAttrConfig.[N]
    array<object>    扩展属性配置列表
  source.extAttrMap
    object    -
  source.extAttrs.[N].className
    string    类名
  source.extAttrs.[N].createTime.date
    integer    -
  source.extAttrs.[N].createTime.day
    integer    -
  source.extAttrs.[N].createTime.hours
    integer    -
  source.extAttrs.[N].createTime.minutes
    integer    -
  source.extAttrs.[N].createTime.month
    integer    -
  source.extAttrs.[N].createTime.nanos
    integer    -
  source.extAttrs.[N].createTime.seconds
    integer    -
  source.extAttrs.[N].createTime.time
    integer    -
  source.extAttrs.[N].createTime.timezoneOffset
    integer    -
  source.extAttrs.[N].createTime.year
    integer    -
  source.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].id
    integer    ID
  source.extAttrs.[N].lastUpdateTime.date
    integer    -
  source.extAttrs.[N].lastUpdateTime.day
    integer    -
  source.extAttrs.[N].lastUpdateTime.hours
    integer    -
  source.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  source.extAttrs.[N].lastUpdateTime.month
    integer    -
  source.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  source.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  source.extAttrs.[N].lastUpdateTime.time
    integer    -
  source.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  source.extAttrs.[N].lastUpdateTime.year
    integer    -
  source.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].name
    string    名称
  source.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  source.extAttrs.[N].rdmExtensionType
    string    扩展类型
  source.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  source.extAttrs.[N].tenant.className
    string    类名
  source.extAttrs.[N].tenant.code
    string    租户编码
  source.extAttrs.[N].tenant.createTime.date
    integer    -
  source.extAttrs.[N].tenant.createTime.day
    integer    -
  source.extAttrs.[N].tenant.createTime.hours
    integer    -
  source.extAttrs.[N].tenant.createTime.minutes
    integer    -
  source.extAttrs.[N].tenant.createTime.month
    integer    -
  source.extAttrs.[N].tenant.createTime.nanos
    integer    -
  source.extAttrs.[N].tenant.createTime.seconds
    integer    -
  source.extAttrs.[N].tenant.createTime.time
    integer    -
  source.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  source.extAttrs.[N].tenant.createTime.year
    integer    -
  source.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  source.extAttrs.[N].tenant.description
    string    描述
  source.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  source.extAttrs.[N].tenant.id
    integer    ID
  source.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  source.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  source.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].tenant.name
    string    名称
  source.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  source.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  source.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.extAttrs.[N].tenant.securityLevel
    string    安全密级
  source.extAttrs.[N].type
    string    类型
  source.extAttrs.[N].value
    object    值
  source.fullPath
    string    用于存储当前节点全路径
  source.graphIndex
    boolean    是否入图
  source.graphLabel
    string    入图标识
  source.id
    integer    ID
  source.inheritAttachTemplate
    boolean    继承附加模板
  source.innerModel
    boolean    是否内部模型
  source.kiaguid
    string    KIA密级
  source.lastUpdateTime.date
    integer    -
  source.lastUpdateTime.day
    integer    -
  source.lastUpdateTime.hours
    integer    -
  source.lastUpdateTime.minutes
    integer    -
  source.lastUpdateTime.month
    integer    -
  source.lastUpdateTime.nanos
    integer    -
  source.lastUpdateTime.seconds
    integer    -
  source.lastUpdateTime.time
    integer    -
  source.lastUpdateTime.timezoneOffset
    integer    -
  source.lastUpdateTime.year
    integer    -
  source.leafFlag
    boolean    是否叶子节点
  source.lifecycleTemplateAttached.[N]
    array<object>    实体绑定的生命周期模板信息
  source.linkxSyncFlag
    boolean    同步Linkx标识
  source.locationAttached
    string    树形节点全路径绑定属性
  source.logicalNumber
    string    DMAP实体逻辑编码
  source.modelType
    string    实体的类型
  source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.name
    string    名称
  source.nameEn
    string    英文名称
  source.parentNode.clazz
    string    类名称
  source.parentNode.id
    integer    ID
  source.rawFullPath
    string    用于存储当前节点原始全路径
  source.rdmDeleteFlag
    integer    是否删除标识
  source.rdmExtensionType
    string    扩展类型
  source.rdmVersion
    integer    系统版本，用于存储MONGO
  source.relationshipType
    string    关系实体类型
  source.rootNode.clazz
    string    类名称
  source.rootNode.id
    integer    ID
  source.runTimeDefaultUnit.[N]
    array<object>    运行态默认单位
  source.securityLevel
    string    安全密级
  source.source.clazz
    string    类名称
  source.source.id
    integer    ID
  source.sourceAlias
    string    关系类型源实体别名
  source.tableName
    string    表名称
  source.target.clazz
    string    类名称
  source.target.id
    integer    ID
  source.targetAlias
    string    关系类型目标实体别名
  source.tenant.className
    string    类名
  source.tenant.code
    string    租户编码
  source.tenant.createTime.date
    integer    -
  source.tenant.createTime.day
    integer    -
  source.tenant.createTime.hours
    integer    -
  source.tenant.createTime.minutes
    integer    -
  source.tenant.createTime.month
    integer    -
  source.tenant.createTime.nanos
    integer    -
  source.tenant.createTime.seconds
    integer    -
  source.tenant.createTime.time
    integer    -
  source.tenant.createTime.timezoneOffset
    integer    -
  source.tenant.createTime.year
    integer    -
  source.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.tenant.dataSource
    string    租户使用的数据源名称
  source.tenant.description
    string    描述
  source.tenant.disableFlag
    boolean    失效标识
  source.tenant.id
    integer    ID
  source.tenant.kiaguid
    string    KIA密级
  source.tenant.lastUpdateTime.date
    integer    -
  source.tenant.lastUpdateTime.day
    integer    -
  source.tenant.lastUpdateTime.hours
    integer    -
  source.tenant.lastUpdateTime.minutes
    integer    -
  source.tenant.lastUpdateTime.month
    integer    -
  source.tenant.lastUpdateTime.nanos
    integer    -
  source.tenant.lastUpdateTime.seconds
    integer    -
  source.tenant.lastUpdateTime.time
    integer    -
  source.tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.tenant.lastUpdateTime.year
    integer    -
  source.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.tenant.name
    string    名称
  source.tenant.rdmDeleteFlag
    integer    是否删除标识
  source.tenant.rdmExtensionType
    string    扩展类型
  source.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.tenant.securityLevel
    string    安全密级
  source.updateRelation
    boolean    是否同步更新关系
  source.versionId
    string    版本UUID
  target.applicationNameEn
    string    所属应用英文名称
  target.className
    string    类名
  target.createTime.date
    integer    -
  target.createTime.day
    integer    -
  target.createTime.hours
    integer    -
  target.createTime.minutes
    integer    -
  target.createTime.month
    integer    -
  target.createTime.nanos
    integer    -
  target.createTime.seconds
    integer    -
  target.createTime.time
    integer    -
  target.createTime.timezoneOffset
    integer    -
  target.createTime.year
    integer    -
  target.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  target.curLifecycleTemplateAttached.[N]
    array<object>    当前绑定的生命周期模板信息
  target.description
    string    描述
  target.descriptionEn
    string    英文描述
  target.designDefaultUnit.[N]
    array<object>    设计态默认单位
  target.displayFlag
    boolean    是否实例界面展示
  target.entityClass
    string    实体类定义
  target.entityNumber
    string    编码
  target.entityRunningVersion
    string    实体在租户环境运行中的版本
  target.entityType
    string    模型业务类型
  target.entityVersion
    string    实体大版本
  target.exaShared
    boolean    扩展属性存储类型：true-共享，false-独享
  target.extAttrConfig.[N]
    array<object>    扩展属性配置列表
  target.extAttrMap
    object    -
  target.extAttrs.[N].className
    string    类名
  target.extAttrs.[N].createTime.date
    integer    -
  target.extAttrs.[N].createTime.day
    integer    -
  target.extAttrs.[N].createTime.hours
    integer    -
  target.extAttrs.[N].createTime.minutes
    integer    -
  target.extAttrs.[N].createTime.month
    integer    -
  target.extAttrs.[N].createTime.nanos
    integer    -
  target.extAttrs.[N].createTime.seconds
    integer    -
  target.extAttrs.[N].createTime.time
    integer    -
  target.extAttrs.[N].createTime.timezoneOffset
    integer    -
  target.extAttrs.[N].createTime.year
    integer    -
  target.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  target.extAttrs.[N].id
    integer    ID
  target.extAttrs.[N].lastUpdateTime.date
    integer    -
  target.extAttrs.[N].lastUpdateTime.day
    integer    -
  target.extAttrs.[N].lastUpdateTime.hours
    integer    -
  target.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  target.extAttrs.[N].lastUpdateTime.month
    integer    -
  target.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  target.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  target.extAttrs.[N].lastUpdateTime.time
    integer    -
  target.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  target.extAttrs.[N].lastUpdateTime.year
    integer    -
  target.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  target.extAttrs.[N].name
    string    名称
  target.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  target.extAttrs.[N].rdmExtensionType
    string    扩展类型
  target.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  target.extAttrs.[N].tenant.className
    string    类名
  target.extAttrs.[N].tenant.code
    string    租户编码
  target.extAttrs.[N].tenant.createTime.date
    integer    -
  target.extAttrs.[N].tenant.createTime.day
    integer    -
  target.extAttrs.[N].tenant.createTime.hours
    integer    -
  target.extAttrs.[N].tenant.createTime.minutes
    integer    -
  target.extAttrs.[N].tenant.createTime.month
    integer    -
  target.extAttrs.[N].tenant.createTime.nanos
    integer    -
  target.extAttrs.[N].tenant.createTime.seconds
    integer    -
  target.extAttrs.[N].tenant.createTime.time
    integer    -
  target.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  target.extAttrs.[N].tenant.createTime.year
    integer    -
  target.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  target.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  target.extAttrs.[N].tenant.description
    string    描述
  target.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  target.extAttrs.[N].tenant.id
    integer    ID
  target.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  target.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  target.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  target.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  target.extAttrs.[N].tenant.name
    string    名称
  target.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  target.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  target.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  target.extAttrs.[N].tenant.securityLevel
    string    安全密级
  target.extAttrs.[N].type
    string    类型
  target.extAttrs.[N].value
    object    值
  target.fullPath
    string    用于存储当前节点全路径
  target.graphIndex
    boolean    是否入图
  target.graphLabel
    string    入图标识
  target.id
    integer    ID
  target.inheritAttachTemplate
    boolean    继承附加模板
  target.innerModel
    boolean    是否内部模型
  target.kiaguid
    string    KIA密级
  target.lastUpdateTime.date
    integer    -
  target.lastUpdateTime.day
    integer    -
  target.lastUpdateTime.hours
    integer    -
  target.lastUpdateTime.minutes
    integer    -
  target.lastUpdateTime.month
    integer    -
  target.lastUpdateTime.nanos
    integer    -
  target.lastUpdateTime.seconds
    integer    -
  target.lastUpdateTime.time
    integer    -
  target.lastUpdateTime.timezoneOffset
    integer    -
  target.lastUpdateTime.year
    integer    -
  target.leafFlag
    boolean    是否叶子节点
  target.lifecycleTemplateAttached.[N]
    array<object>    实体绑定的生命周期模板信息
  target.linkxSyncFlag
    boolean    同步Linkx标识
  target.locationAttached
    string    树形节点全路径绑定属性
  target.logicalNumber
    string    DMAP实体逻辑编码
  target.modelType
    string    实体的类型
  target.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  target.name
    string    名称
  target.nameEn
    string    英文名称
  target.parentNode.clazz
    string    类名称
  target.parentNode.id
    integer    ID
  target.rawFullPath
    string    用于存储当前节点原始全路径
  target.rdmDeleteFlag
    integer    是否删除标识
  target.rdmExtensionType
    string    扩展类型
  target.rdmVersion
    integer    系统版本，用于存储MONGO
  target.relationshipType
    string    关系实体类型
  target.rootNode.clazz
    string    类名称
  target.rootNode.id
    integer    ID
  target.runTimeDefaultUnit.[N]
    array<object>    运行态默认单位
  target.securityLevel
    string    安全密级
  target.source.clazz
    string    类名称
  target.source.id
    integer    ID
  target.sourceAlias
    string    关系类型源实体别名
  target.tableName
    string    表名称
  target.target.clazz
    string    类名称
  target.target.id
    integer    ID
  target.targetAlias
    string    关系类型目标实体别名
  target.tenant.className
    string    类名
  target.tenant.code
    string    租户编码
  target.tenant.createTime.date
    integer    -
  target.tenant.createTime.day
    integer    -
  target.tenant.createTime.hours
    integer    -
  target.tenant.createTime.minutes
    integer    -
  target.tenant.createTime.month
    integer    -
  target.tenant.createTime.nanos
    integer    -
  target.tenant.createTime.seconds
    integer    -
  target.tenant.createTime.time
    integer    -
  target.tenant.createTime.timezoneOffset
    integer    -
  target.tenant.createTime.year
    integer    -
  target.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  target.tenant.dataSource
    string    租户使用的数据源名称
  target.tenant.description
    string    描述
  target.tenant.disableFlag
    boolean    失效标识
  target.tenant.id
    integer    ID
  target.tenant.kiaguid
    string    KIA密级
  target.tenant.lastUpdateTime.date
    integer    -
  target.tenant.lastUpdateTime.day
    integer    -
  target.tenant.lastUpdateTime.hours
    integer    -
  target.tenant.lastUpdateTime.minutes
    integer    -
  target.tenant.lastUpdateTime.month
    integer    -
  target.tenant.lastUpdateTime.nanos
    integer    -
  target.tenant.lastUpdateTime.seconds
    integer    -
  target.tenant.lastUpdateTime.time
    integer    -
  target.tenant.lastUpdateTime.timezoneOffset
    integer    -
  target.tenant.lastUpdateTime.year
    integer    -
  target.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  target.tenant.name
    string    名称
  target.tenant.rdmDeleteFlag
    integer    是否删除标识
  target.tenant.rdmExtensionType
    string    扩展类型
  target.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  target.tenant.securityLevel
    string    安全密级
  target.updateRelation
    boolean    是否同步更新关系
  target.versionId
    string    版本UUID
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
