# CreateXDmPermissionXdmPermission

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPermission/create`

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
    optional    integer    body    控制对象的id
  --params.controlledObjectName
    optional    string    body    控制对象的名称
  --params.controlledObjectType
    optional    string    body    控制类型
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
  --params.operation.clazz
    optional    string    body    类名称
  --params.operation.id
    optional    integer    body    ID
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT CreateXDmPermissionXdmPermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateXDmPermissionXdmPermission --skeleton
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
      "operation": {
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
hcloud IDT CreateXDmPermissionXdmPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  className
    string    类名
  controlledObjectId
    integer    控制对象的id
  controlledObjectName
    string    控制对象的名称
  controlledObjectType
    string    控制类型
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
  operation.className
    string    类名
  operation.code
    string    流水码
  operation.createTime.date
    integer    -
  operation.createTime.day
    integer    -
  operation.createTime.hours
    integer    -
  operation.createTime.minutes
    integer    -
  operation.createTime.month
    integer    -
  operation.createTime.nanos
    integer    -
  operation.createTime.seconds
    integer    -
  operation.createTime.time
    integer    -
  operation.createTime.timezoneOffset
    integer    -
  operation.createTime.year
    integer    -
  operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  operation.description
    string    描述
  operation.id
    integer    ID
  operation.lastUpdateTime.date
    integer    -
  operation.lastUpdateTime.day
    integer    -
  operation.lastUpdateTime.hours
    integer    -
  operation.lastUpdateTime.minutes
    integer    -
  operation.lastUpdateTime.month
    integer    -
  operation.lastUpdateTime.nanos
    integer    -
  operation.lastUpdateTime.seconds
    integer    -
  operation.lastUpdateTime.time
    integer    -
  operation.lastUpdateTime.timezoneOffset
    integer    -
  operation.lastUpdateTime.year
    integer    -
  operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  operation.name
    string    中文名称
  operation.nameEn
    string    英文名称
  operation.rdmDeleteFlag
    integer    是否删除标识
  operation.rdmExtensionType
    string    扩展类型
  operation.rdmVersion
    integer    系统版本，用于存储MONGO
  operation.tenant.className
    string    类名
  operation.tenant.code
    string    租户编码
  operation.tenant.createTime.date
    integer    -
  operation.tenant.createTime.day
    integer    -
  operation.tenant.createTime.hours
    integer    -
  operation.tenant.createTime.minutes
    integer    -
  operation.tenant.createTime.month
    integer    -
  operation.tenant.createTime.nanos
    integer    -
  operation.tenant.createTime.seconds
    integer    -
  operation.tenant.createTime.time
    integer    -
  operation.tenant.createTime.timezoneOffset
    integer    -
  operation.tenant.createTime.year
    integer    -
  operation.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  operation.tenant.dataSource
    string    租户使用的数据源名称
  operation.tenant.description
    string    描述
  operation.tenant.disableFlag
    boolean    失效标识
  operation.tenant.id
    integer    ID
  operation.tenant.kiaguid
    string    KIA密级
  operation.tenant.lastUpdateTime.date
    integer    -
  operation.tenant.lastUpdateTime.day
    integer    -
  operation.tenant.lastUpdateTime.hours
    integer    -
  operation.tenant.lastUpdateTime.minutes
    integer    -
  operation.tenant.lastUpdateTime.month
    integer    -
  operation.tenant.lastUpdateTime.nanos
    integer    -
  operation.tenant.lastUpdateTime.seconds
    integer    -
  operation.tenant.lastUpdateTime.time
    integer    -
  operation.tenant.lastUpdateTime.timezoneOffset
    integer    -
  operation.tenant.lastUpdateTime.year
    integer    -
  operation.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  operation.tenant.name
    string    名称
  operation.tenant.rdmDeleteFlag
    integer    是否删除标识
  operation.tenant.rdmExtensionType
    string    扩展类型
  operation.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  operation.tenant.securityLevel
    string    安全密级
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
  "operation": {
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
