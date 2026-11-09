# UpdateLifecycleInfoLifecycleTemplate

更新运行态模型绑定的生命周期模板

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/LifecycleTemplate/updateLifecycleInfo`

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
  --params.applicationNameEn
    optional    string    body    所属应用英文名称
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
  --params.curLifecycleTemplateAttached.[N]
    optional    array<object>    body    当前绑定的生命周期模板信息
  --params.description
    optional    string    body    描述
  --params.descriptionEn
    optional    string    body    英文描述
  --params.designDefaultUnit.[N]
    optional    array<object>    body    设计态默认单位
  --params.displayFlag
    optional    boolean    body    是否实例界面展示
  --params.entityClass
    optional    string    body    实体类定义
  --params.entityNumber
    optional    string    body    编码
  --params.entityType
    optional    string    body    模型业务类型
  --params.entityVersion
    optional    string    body    实体大版本
  --params.exaShared
    optional    boolean    body    扩展属性存储类型：true-共享，false-独享
  --params.extAttrConfig.[N]
    optional    array<object>    body    扩展属性配置列表
  --params.extAttrMap
    optional    object    body    -
  --params.extAttrs.[N].name
    optional    string    body    名称
  --params.extAttrs.[N].value
    optional    object    body    值
  --params.graphIndex
    optional    boolean    body    是否入图
  --params.graphLabel
    optional    string    body    入图标识
  --params.id
    optional    integer    body    ID
  --params.inheritAttachTemplate
    optional    boolean    body    继承附加模板
  --params.innerModel
    optional    boolean    body    是否内部模型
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
  --params.lifecycleTemplateAttached.[N]
    optional    array<object>    body    实体绑定的生命周期模板信息
  --params.locationAttached
    optional    string    body    树形节点全路径绑定属性
  --params.logicalNumber
    optional    string    body    DMAP实体逻辑编码
  --params.modelType
    optional    string    body    实体的类型
  --params.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.name
    optional    string    body    名称
  --params.nameEn
    optional    string    body    英文名称
  --params.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.parentNode.clazz
    optional    string    body    类名称
  --params.parentNode.id
    optional    integer    body    ID
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.relationshipType
    optional    string    body    关系实体类型
  --params.runTimeDefaultUnit.[N]
    optional    array<object>    body    运行态默认单位
  --params.securityLevel
    optional    string    body    安全级别
  --params.source.clazz
    optional    string    body    类名称
  --params.source.id
    optional    integer    body    ID
  --params.sourceAlias
    optional    string    body    关系类型源实体别名
  --params.tableName
    optional    string    body    表名称
  --params.target.clazz
    optional    string    body    类名称
  --params.target.id
    optional    integer    body    ID
  --params.targetAlias
    optional    string    body    关系类型目标实体别名
  --params.updateRelation
    optional    boolean    body    是否同步更新关系
  --params.versionId
    optional    string    body    版本UUID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateLifecycleInfoLifecycleTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateLifecycleInfoLifecycleTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "applicationNameEn": "string",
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
      "entityType": "string",
      "entityVersion": "string",
      "exaShared": true,
      "extAttrConfig": [
        {}
      ],
      "extAttrMap": {},
      "extAttrs": [
        {
          "name": "string",
          "value": {}
        }
      ],
      "graphIndex": false,
      "graphLabel": "string",
      "id": 0,
      "inheritAttachTemplate": true,
      "innerModel": true,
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
      "lifecycleTemplateAttached": [
        {}
      ],
      "locationAttached": "string",
      "logicalNumber": "string",
      "modelType": "string",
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
      "rdmExtensionType": "string",
      "relationshipType": "string",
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
      "updateRelation": true,
      "versionId": "string"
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
hcloud IDT UpdateLifecycleInfoLifecycleTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applicationNameEn
    string    所属应用英文名称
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
  curLifecycleTemplateAttached.[N]
    array<object>    当前绑定的生命周期模板信息
  description
    string    描述
  descriptionEn
    string    英文描述
  designDefaultUnit.[N]
    array<object>    设计态默认单位
  displayFlag
    boolean    是否实例界面展示
  entityClass
    string    实体类定义
  entityNumber
    string    编码
  entityRunningVersion
    string    实体在租户环境运行中的版本
  entityType
    string    模型业务类型
  entityVersion
    string    实体大版本
  exaShared
    boolean    扩展属性存储类型：true-共享，false-独享
  extAttrConfig.[N]
    array<object>    扩展属性配置列表
  extAttrMap
    object    -
  extAttrs.[N].className
    string    类名
  extAttrs.[N].createTime.date
    integer    -
  extAttrs.[N].createTime.day
    integer    -
  extAttrs.[N].createTime.hours
    integer    -
  extAttrs.[N].createTime.minutes
    integer    -
  extAttrs.[N].createTime.month
    integer    -
  extAttrs.[N].createTime.nanos
    integer    -
  extAttrs.[N].createTime.seconds
    integer    -
  extAttrs.[N].createTime.time
    integer    -
  extAttrs.[N].createTime.timezoneOffset
    integer    -
  extAttrs.[N].createTime.year
    integer    -
  extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].id
    integer    ID
  extAttrs.[N].lastUpdateTime.date
    integer    -
  extAttrs.[N].lastUpdateTime.day
    integer    -
  extAttrs.[N].lastUpdateTime.hours
    integer    -
  extAttrs.[N].lastUpdateTime.minutes
    integer    -
  extAttrs.[N].lastUpdateTime.month
    integer    -
  extAttrs.[N].lastUpdateTime.nanos
    integer    -
  extAttrs.[N].lastUpdateTime.seconds
    integer    -
  extAttrs.[N].lastUpdateTime.time
    integer    -
  extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  extAttrs.[N].lastUpdateTime.year
    integer    -
  extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].name
    string    名称
  extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  extAttrs.[N].rdmExtensionType
    string    扩展类型
  extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  extAttrs.[N].tenant.className
    string    类名
  extAttrs.[N].tenant.code
    string    租户编码
  extAttrs.[N].tenant.createTime.date
    integer    -
  extAttrs.[N].tenant.createTime.day
    integer    -
  extAttrs.[N].tenant.createTime.hours
    integer    -
  extAttrs.[N].tenant.createTime.minutes
    integer    -
  extAttrs.[N].tenant.createTime.month
    integer    -
  extAttrs.[N].tenant.createTime.nanos
    integer    -
  extAttrs.[N].tenant.createTime.seconds
    integer    -
  extAttrs.[N].tenant.createTime.time
    integer    -
  extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  extAttrs.[N].tenant.createTime.year
    integer    -
  extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  extAttrs.[N].tenant.description
    string    描述
  extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  extAttrs.[N].tenant.id
    integer    ID
  extAttrs.[N].tenant.kiaguid
    string    KIA密级
  extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].tenant.name
    string    名称
  extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  extAttrs.[N].tenant.securityLevel
    string    安全密级
  extAttrs.[N].type
    string    类型
  extAttrs.[N].value
    object    值
  fullPath
    string    用于存储当前节点全路径
  graphIndex
    boolean    是否入图
  graphLabel
    string    入图标识
  id
    integer    ID
  inheritAttachTemplate
    boolean    继承附加模板
  innerModel
    boolean    是否内部模型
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
  leafFlag
    boolean    是否叶子节点
  lifecycleTemplateAttached.[N]
    array<object>    实体绑定的生命周期模板信息
  linkxSyncFlag
    boolean    同步Linkx标识
  locationAttached
    string    树形节点全路径绑定属性
  logicalNumber
    string    DMAP实体逻辑编码
  modelType
    string    实体的类型
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameEn
    string    英文名称
  parentNode.clazz
    string    类名称
  parentNode.id
    integer    ID
  rawFullPath
    string    用于存储当前节点原始全路径
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  relationshipType
    string    关系实体类型
  rootNode.clazz
    string    类名称
  rootNode.id
    integer    ID
  runTimeDefaultUnit.[N]
    array<object>    运行态默认单位
  securityLevel
    string    安全密级
  source.clazz
    string    类名称
  source.id
    integer    ID
  sourceAlias
    string    关系类型源实体别名
  tableName
    string    表名称
  target.clazz
    string    类名称
  target.id
    integer    ID
  targetAlias
    string    关系类型目标实体别名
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
  updateRelation
    boolean    是否同步更新关系
  versionId
    string    版本UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
