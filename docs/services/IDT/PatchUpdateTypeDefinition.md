# PatchUpdateTypeDefinition

batchUpdate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/TypeDefinition/batchUpdate`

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
  --params.[N].applicationNameEn
    optional    string    body    所属应用英文名称
  --params.[N].createTime.date
    optional    integer    body    -
  --params.[N].createTime.hours
    optional    integer    body    -
  --params.[N].createTime.minutes
    optional    integer    body    -
  --params.[N].createTime.month
    optional    integer    body    -
  --params.[N].createTime.nanos
    optional    integer    body    -
  --params.[N].createTime.seconds
    optional    integer    body    -
  --params.[N].createTime.time
    optional    integer    body    -
  --params.[N].createTime.year
    optional    integer    body    -
  --params.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].curLifecycleTemplateAttached.[N]
    optional    array<object>    body    当前绑定的生命周期模板信息
  --params.[N].description
    optional    string    body    描述
  --params.[N].descriptionEn
    optional    string    body    英文描述
  --params.[N].designDefaultUnit.[N]
    optional    array<object>    body    设计态默认单位
  --params.[N].displayFlag
    optional    boolean    body    是否实例界面展示
  --params.[N].entityClass
    optional    string    body    实体类定义
  --params.[N].entityNumber
    optional    string    body    编码
  --params.[N].entityType
    optional    string    body    模型业务类型
  --params.[N].entityVersion
    optional    string    body    实体大版本
  --params.[N].exaShared
    optional    boolean    body    扩展属性存储类型：true-共享，false-独享
  --params.[N].extAttrConfig.[N]
    optional    array<object>    body    扩展属性配置列表
  --params.[N].extAttrMap
    optional    object    body    -
  --params.[N].extAttrs.[N].name
    optional    string    body    名称
  --params.[N].extAttrs.[N].value
    optional    object    body    值
  --params.[N].graphIndex
    optional    boolean    body    是否入图
  --params.[N].graphLabel
    optional    string    body    入图标识
  --params.[N].id
    optional    integer    body    ID
  --params.[N].inheritAttachTemplate
    optional    boolean    body    继承附加模板
  --params.[N].innerModel
    optional    boolean    body    是否内部模型
  --params.[N].kiaguid
    optional    string    body    关键信息资产ID
  --params.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.[N].lifecycleTemplateAttached.[N]
    optional    array<object>    body    实体绑定的生命周期模板信息
  --params.[N].locationAttached
    optional    string    body    树形节点全路径绑定属性
  --params.[N].logicalNumber
    optional    string    body    DMAP实体逻辑编码
  --params.[N].modelType
    optional    string    body    实体的类型
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].nameEn
    optional    string    body    英文名称
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.[N].parentNode.clazz
    optional    string    body    类名称
  --params.[N].parentNode.id
    optional    integer    body    ID
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].relationshipType
    optional    string    body    关系实体类型
  --params.[N].runTimeDefaultUnit.[N]
    optional    array<object>    body    运行态默认单位
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].source.clazz
    optional    string    body    类名称
  --params.[N].source.id
    optional    integer    body    ID
  --params.[N].sourceAlias
    optional    string    body    关系类型源实体别名
  --params.[N].tableName
    optional    string    body    表名称
  --params.[N].target.clazz
    optional    string    body    类名称
  --params.[N].target.id
    optional    integer    body    ID
  --params.[N].targetAlias
    optional    string    body    关系类型目标实体别名
  --params.[N].updateRelation
    optional    boolean    body    是否同步更新关系
  --params.[N].versionId
    optional    string    body    版本UUID
```

## 请求示例

1. 执行 `hcloud IDT PatchUpdateTypeDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchUpdateTypeDefinition --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "applicationNameEn": "value",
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
        "curLifecycleTemplateAttached": [
          {}
        ],
        "description": "value",
        "descriptionEn": "value",
        "designDefaultUnit": [
          {}
        ],
        "displayFlag": true,
        "entityClass": "value",
        "entityNumber": "value",
        "entityType": "value",
        "entityVersion": "value",
        "exaShared": true,
        "extAttrConfig": [
          {}
        ],
        "extAttrMap": "value",
        "extAttrs": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "graphIndex": true,
        "graphLabel": "value",
        "id": 1,
        "inheritAttachTemplate": true,
        "innerModel": true,
        "kiaguid": "value",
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
        "lifecycleTemplateAttached": [
          {}
        ],
        "locationAttached": "value",
        "logicalNumber": "value",
        "modelType": "value",
        "modifier": "value",
        "name": "value",
        "nameEn": "value",
        "needSetNullAttrs": [
          {}
        ],
        "parentNode": {
          "clazz": "value",
          "id": 1
        },
        "rdmExtensionType": "value",
        "relationshipType": "value",
        "runTimeDefaultUnit": [
          {}
        ],
        "securityLevel": "value",
        "source": {
          "clazz": "value",
          "id": 1
        },
        "sourceAlias": "value",
        "tableName": "value",
        "target": {
          "clazz": "value",
          "id": 1
        },
        "targetAlias": "value",
        "updateRelation": true,
        "versionId": "value"
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchUpdateTypeDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].applicationNameEn
    string    所属应用英文名称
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
  [N].curLifecycleTemplateAttached.[N]
    array<object>    当前绑定的生命周期模板信息
  [N].description
    string    描述
  [N].descriptionEn
    string    英文描述
  [N].designDefaultUnit.[N]
    array<object>    设计态默认单位
  [N].displayFlag
    boolean    是否实例界面展示
  [N].entityClass
    string    实体类定义
  [N].entityNumber
    string    编码
  [N].entityRunningVersion
    string    实体在租户环境运行中的版本
  [N].entityType
    string    模型业务类型
  [N].entityVersion
    string    实体大版本
  [N].exaShared
    boolean    扩展属性存储类型：true-共享，false-独享
  [N].extAttrConfig.[N]
    array<object>    扩展属性配置列表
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
  [N].graphIndex
    boolean    是否入图
  [N].graphLabel
    string    入图标识
  [N].id
    integer    ID
  [N].inheritAttachTemplate
    boolean    继承附加模板
  [N].innerModel
    boolean    是否内部模型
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
  [N].leafFlag
    boolean    是否叶子节点
  [N].lifecycleTemplateAttached.[N]
    array<object>    实体绑定的生命周期模板信息
  [N].linkxSyncFlag
    boolean    同步Linkx标识
  [N].locationAttached
    string    树形节点全路径绑定属性
  [N].logicalNumber
    string    DMAP实体逻辑编码
  [N].modelType
    string    实体的类型
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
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
  [N].relationshipType
    string    关系实体类型
  [N].rootNode.clazz
    string    类名称
  [N].rootNode.id
    integer    ID
  [N].runTimeDefaultUnit.[N]
    array<object>    运行态默认单位
  [N].securityLevel
    string    安全密级
  [N].source.clazz
    string    类名称
  [N].source.id
    integer    ID
  [N].sourceAlias
    string    关系类型源实体别名
  [N].tableName
    string    表名称
  [N].target.clazz
    string    类名称
  [N].target.id
    integer    ID
  [N].targetAlias
    string    关系类型目标实体别名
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
  [N].updateRelation
    boolean    是否同步更新关系
  [N].versionId
    string    版本UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
