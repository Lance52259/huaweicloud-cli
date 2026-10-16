# CreateXDmPolicyXdmPolicy

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPolicy/create`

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
  --params.controlledObjectId
    optional    integer    body    受控对象id
  --params.controlledObjectName
    optional    string    body    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  --params.controlledObjectType
    optional    string    body    受控对象类型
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
  --params.dataEntityId
    optional    integer    body    数据实体id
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
    optional    string    body    修改人
  --params.negtive
    optional    boolean    body    是否黑名单
  --params.policySet.clazz
    optional    string    body    类名称
  --params.policySet.id
    optional    integer    body    ID
  --params.principal.clazz
    optional    string    body    类名称
  --params.principal.id
    optional    integer    body    ID
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT CreateXDmPolicyXdmPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateXDmPolicyXdmPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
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
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT CreateXDmPolicyXdmPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  className
    string    类名
  controlledObjectId
    integer    受控对象id
  controlledObjectName
    string    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  controlledObjectType
    string    受控对象类型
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
  dataEntityId
    integer    数据实体id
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
  negtive
    boolean    是否黑名单
  policySet.className
    string    类名
  policySet.code
    string    编码
  policySet.createTime.date
    integer    -
  policySet.createTime.day
    integer    -
  policySet.createTime.hours
    integer    -
  policySet.createTime.minutes
    integer    -
  policySet.createTime.month
    integer    -
  policySet.createTime.nanos
    integer    -
  policySet.createTime.seconds
    integer    -
  policySet.createTime.time
    integer    -
  policySet.createTime.timezoneOffset
    integer    -
  policySet.createTime.year
    integer    -
  policySet.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  policySet.description
    string    中文描述
  policySet.descriptionEn
    string    英文描述
  policySet.fullPath
    string    用于存储当前节点全路径
  policySet.id
    integer    ID
  policySet.lastUpdateTime.date
    integer    -
  policySet.lastUpdateTime.day
    integer    -
  policySet.lastUpdateTime.hours
    integer    -
  policySet.lastUpdateTime.minutes
    integer    -
  policySet.lastUpdateTime.month
    integer    -
  policySet.lastUpdateTime.nanos
    integer    -
  policySet.lastUpdateTime.seconds
    integer    -
  policySet.lastUpdateTime.time
    integer    -
  policySet.lastUpdateTime.timezoneOffset
    integer    -
  policySet.lastUpdateTime.year
    integer    -
  policySet.leafFlag
    boolean    是否叶子节点
  policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  policySet.name
    string    中文名称
  policySet.nameEn
    string    英文名称
  policySet.parentNode.clazz
    string    类名称
  policySet.parentNode.id
    integer    ID
  policySet.rawFullPath
    string    用于存储当前节点原始全路径
  policySet.rdmDeleteFlag
    integer    是否删除标识
  policySet.rdmExtensionType
    string    扩展类型
  policySet.rdmVersion
    integer    系统版本，用于存储MONGO
  policySet.rootNode.clazz
    string    类名称
  policySet.rootNode.id
    integer    ID
  policySet.tenant.className
    string    类名
  policySet.tenant.code
    string    租户编码
  policySet.tenant.createTime.date
    integer    -
  policySet.tenant.createTime.day
    integer    -
  policySet.tenant.createTime.hours
    integer    -
  policySet.tenant.createTime.minutes
    integer    -
  policySet.tenant.createTime.month
    integer    -
  policySet.tenant.createTime.nanos
    integer    -
  policySet.tenant.createTime.seconds
    integer    -
  policySet.tenant.createTime.time
    integer    -
  policySet.tenant.createTime.timezoneOffset
    integer    -
  policySet.tenant.createTime.year
    integer    -
  policySet.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  policySet.tenant.dataSource
    string    租户使用的数据源名称
  policySet.tenant.description
    string    描述
  policySet.tenant.disableFlag
    boolean    失效标识
  policySet.tenant.id
    integer    ID
  policySet.tenant.kiaguid
    string    KIA密级
  policySet.tenant.lastUpdateTime.date
    integer    -
  policySet.tenant.lastUpdateTime.day
    integer    -
  policySet.tenant.lastUpdateTime.hours
    integer    -
  policySet.tenant.lastUpdateTime.minutes
    integer    -
  policySet.tenant.lastUpdateTime.month
    integer    -
  policySet.tenant.lastUpdateTime.nanos
    integer    -
  policySet.tenant.lastUpdateTime.seconds
    integer    -
  policySet.tenant.lastUpdateTime.time
    integer    -
  policySet.tenant.lastUpdateTime.timezoneOffset
    integer    -
  policySet.tenant.lastUpdateTime.year
    integer    -
  policySet.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  policySet.tenant.name
    string    名称
  policySet.tenant.rdmDeleteFlag
    integer    是否删除标识
  policySet.tenant.rdmExtensionType
    string    扩展类型
  policySet.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  policySet.tenant.securityLevel
    string    安全密级
  principal.clazz
    string    类名称
  principal.id
    integer    ID
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
