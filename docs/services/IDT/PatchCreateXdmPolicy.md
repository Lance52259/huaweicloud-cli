# PatchCreateXdmPolicy

batchCreate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPolicy/batchCreate`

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
  --params.[N].controlledObjectId
    optional    integer    body    受控对象id
  --params.[N].controlledObjectName
    optional    string    body    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  --params.[N].controlledObjectType
    optional    string    body    受控对象类型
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
    optional    string    body    创建者
  --params.[N].dataEntityId
    optional    integer    body    数据实体id
  --params.[N].id
    optional    integer    body    ID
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
  --params.[N].modifier
    optional    string    body    修改人
  --params.[N].negtive
    optional    boolean    body    是否黑名单
  --params.[N].policySet.clazz
    optional    string    body    类名称
  --params.[N].policySet.id
    optional    integer    body    ID
  --params.[N].principal.clazz
    optional    string    body    类名称
  --params.[N].principal.id
    optional    integer    body    ID
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT PatchCreateXdmPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchCreateXdmPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "controlledObjectId": 1,
        "controlledObjectName": "value",
        "controlledObjectType": "value",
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
        "dataEntityId": 1,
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
        "negtive": true,
        "policySet": {
          "clazz": "value",
          "id": 1
        },
        "principal": {
          "clazz": "value",
          "id": 1
        },
        "rdmExtensionType": "value",
        "tenant": {
          "clazz": "value",
          "id": 1
        }
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchCreateXdmPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名
  [N].controlledObjectId
    integer    受控对象id
  [N].controlledObjectName
    string    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  [N].controlledObjectType
    string    受控对象类型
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
  [N].dataEntityId
    integer    数据实体id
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
  [N].negtive
    boolean    是否黑名单
  [N].policySet.className
    string    类名
  [N].policySet.code
    string    编码
  [N].policySet.createTime.date
    integer    -
  [N].policySet.createTime.day
    integer    -
  [N].policySet.createTime.hours
    integer    -
  [N].policySet.createTime.minutes
    integer    -
  [N].policySet.createTime.month
    integer    -
  [N].policySet.createTime.nanos
    integer    -
  [N].policySet.createTime.seconds
    integer    -
  [N].policySet.createTime.time
    integer    -
  [N].policySet.createTime.timezoneOffset
    integer    -
  [N].policySet.createTime.year
    integer    -
  [N].policySet.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.description
    string    中文描述
  [N].policySet.descriptionEn
    string    英文描述
  [N].policySet.fullPath
    string    用于存储当前节点全路径
  [N].policySet.id
    integer    ID
  [N].policySet.lastUpdateTime.date
    integer    -
  [N].policySet.lastUpdateTime.day
    integer    -
  [N].policySet.lastUpdateTime.hours
    integer    -
  [N].policySet.lastUpdateTime.minutes
    integer    -
  [N].policySet.lastUpdateTime.month
    integer    -
  [N].policySet.lastUpdateTime.nanos
    integer    -
  [N].policySet.lastUpdateTime.seconds
    integer    -
  [N].policySet.lastUpdateTime.time
    integer    -
  [N].policySet.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.lastUpdateTime.year
    integer    -
  [N].policySet.leafFlag
    boolean    是否叶子节点
  [N].policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.name
    string    中文名称
  [N].policySet.nameEn
    string    英文名称
  [N].policySet.parentNode.clazz
    string    类名称
  [N].policySet.parentNode.id
    integer    ID
  [N].policySet.rawFullPath
    string    用于存储当前节点原始全路径
  [N].policySet.rdmDeleteFlag
    integer    是否删除标识
  [N].policySet.rdmExtensionType
    string    扩展类型
  [N].policySet.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policySet.rootNode.clazz
    string    类名称
  [N].policySet.rootNode.id
    integer    ID
  [N].policySet.tenant.className
    string    类名
  [N].policySet.tenant.code
    string    租户编码
  [N].policySet.tenant.createTime.date
    integer    -
  [N].policySet.tenant.createTime.day
    integer    -
  [N].policySet.tenant.createTime.hours
    integer    -
  [N].policySet.tenant.createTime.minutes
    integer    -
  [N].policySet.tenant.createTime.month
    integer    -
  [N].policySet.tenant.createTime.nanos
    integer    -
  [N].policySet.tenant.createTime.seconds
    integer    -
  [N].policySet.tenant.createTime.time
    integer    -
  [N].policySet.tenant.createTime.timezoneOffset
    integer    -
  [N].policySet.tenant.createTime.year
    integer    -
  [N].policySet.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.tenant.dataSource
    string    租户使用的数据源名称
  [N].policySet.tenant.description
    string    描述
  [N].policySet.tenant.disableFlag
    boolean    失效标识
  [N].policySet.tenant.id
    integer    ID
  [N].policySet.tenant.kiaguid
    string    KIA密级
  [N].policySet.tenant.lastUpdateTime.date
    integer    -
  [N].policySet.tenant.lastUpdateTime.day
    integer    -
  [N].policySet.tenant.lastUpdateTime.hours
    integer    -
  [N].policySet.tenant.lastUpdateTime.minutes
    integer    -
  [N].policySet.tenant.lastUpdateTime.month
    integer    -
  [N].policySet.tenant.lastUpdateTime.nanos
    integer    -
  [N].policySet.tenant.lastUpdateTime.seconds
    integer    -
  [N].policySet.tenant.lastUpdateTime.time
    integer    -
  [N].policySet.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.tenant.lastUpdateTime.year
    integer    -
  [N].policySet.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policySet.tenant.name
    string    名称
  [N].policySet.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].policySet.tenant.rdmExtensionType
    string    扩展类型
  [N].policySet.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policySet.tenant.securityLevel
    string    安全密级
  [N].principal.clazz
    string    类名称
  [N].principal.id
    integer    ID
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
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
    "controlledObjectId": 0,
    "controlledObjectName": "string",
    "controlledObjectType": "string",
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
    "dataEntityId": 0,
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
    "negtive": true,
    "policySet": {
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
      "description": "string",
      "descriptionEn": "string",
      "fullPath": "string",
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
    },
    "principal": {
      "clazz": "string",
      "id": 0
    },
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
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
