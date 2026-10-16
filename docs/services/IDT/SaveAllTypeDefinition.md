# SaveAllTypeDefinition

saveAll

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/TypeDefinition/saveAll`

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
  --params.[N].entityRunningVersion
    optional    string    body    实体在租户环境运行中的版本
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
    optional    string    body    KIA密级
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
  --params.[N].linkxSyncFlag
    optional    boolean    body    同步Linkx标识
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
    optional    array<string>    body    设置NULL值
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
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].updateRelation
    optional    boolean    body    是否同步更新关系
  --params.[N].versionId
    optional    string    body    版本UUID
```

## 请求示例

1. 执行 `hcloud IDT SaveAllTypeDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveAllTypeDefinition --skeleton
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
        "entityRunningVersion": "value",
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
        "linkxSyncFlag": true,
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
        "tenant": {
          "clazz": "value",
          "id": 1
        },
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
hcloud IDT SaveAllTypeDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
0
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
