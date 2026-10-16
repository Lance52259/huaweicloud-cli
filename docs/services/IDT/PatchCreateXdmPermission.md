# PatchCreateXdmPermission

batchCreate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPermission/batchCreate`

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
    optional    integer    body    控制对象的id
  --params.[N].controlledObjectName
    optional    string    body    控制对象的名称
  --params.[N].controlledObjectType
    optional    string    body    控制类型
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
  --params.[N].operation.clazz
    optional    string    body    类名称
  --params.[N].operation.id
    optional    integer    body    ID
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT PatchCreateXdmPermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchCreateXdmPermission --skeleton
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
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchCreateXdmPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名
  [N].controlledObjectId
    integer    控制对象的id
  [N].controlledObjectName
    string    控制对象的名称
  [N].controlledObjectType
    string    控制类型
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
  [N].operation.className
    string    类名
  [N].operation.code
    string    流水码
  [N].operation.createTime.date
    integer    -
  [N].operation.createTime.day
    integer    -
  [N].operation.createTime.hours
    integer    -
  [N].operation.createTime.minutes
    integer    -
  [N].operation.createTime.month
    integer    -
  [N].operation.createTime.nanos
    integer    -
  [N].operation.createTime.seconds
    integer    -
  [N].operation.createTime.time
    integer    -
  [N].operation.createTime.timezoneOffset
    integer    -
  [N].operation.createTime.year
    integer    -
  [N].operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].operation.description
    string    描述
  [N].operation.id
    integer    ID
  [N].operation.lastUpdateTime.date
    integer    -
  [N].operation.lastUpdateTime.day
    integer    -
  [N].operation.lastUpdateTime.hours
    integer    -
  [N].operation.lastUpdateTime.minutes
    integer    -
  [N].operation.lastUpdateTime.month
    integer    -
  [N].operation.lastUpdateTime.nanos
    integer    -
  [N].operation.lastUpdateTime.seconds
    integer    -
  [N].operation.lastUpdateTime.time
    integer    -
  [N].operation.lastUpdateTime.timezoneOffset
    integer    -
  [N].operation.lastUpdateTime.year
    integer    -
  [N].operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].operation.name
    string    中文名称
  [N].operation.nameEn
    string    英文名称
  [N].operation.rdmDeleteFlag
    integer    是否删除标识
  [N].operation.rdmExtensionType
    string    扩展类型
  [N].operation.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].operation.tenant.className
    string    类名
  [N].operation.tenant.code
    string    租户编码
  [N].operation.tenant.createTime.date
    integer    -
  [N].operation.tenant.createTime.day
    integer    -
  [N].operation.tenant.createTime.hours
    integer    -
  [N].operation.tenant.createTime.minutes
    integer    -
  [N].operation.tenant.createTime.month
    integer    -
  [N].operation.tenant.createTime.nanos
    integer    -
  [N].operation.tenant.createTime.seconds
    integer    -
  [N].operation.tenant.createTime.time
    integer    -
  [N].operation.tenant.createTime.timezoneOffset
    integer    -
  [N].operation.tenant.createTime.year
    integer    -
  [N].operation.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].operation.tenant.dataSource
    string    租户使用的数据源名称
  [N].operation.tenant.description
    string    描述
  [N].operation.tenant.disableFlag
    boolean    失效标识
  [N].operation.tenant.id
    integer    ID
  [N].operation.tenant.kiaguid
    string    KIA密级
  [N].operation.tenant.lastUpdateTime.date
    integer    -
  [N].operation.tenant.lastUpdateTime.day
    integer    -
  [N].operation.tenant.lastUpdateTime.hours
    integer    -
  [N].operation.tenant.lastUpdateTime.minutes
    integer    -
  [N].operation.tenant.lastUpdateTime.month
    integer    -
  [N].operation.tenant.lastUpdateTime.nanos
    integer    -
  [N].operation.tenant.lastUpdateTime.seconds
    integer    -
  [N].operation.tenant.lastUpdateTime.time
    integer    -
  [N].operation.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].operation.tenant.lastUpdateTime.year
    integer    -
  [N].operation.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].operation.tenant.name
    string    名称
  [N].operation.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].operation.tenant.rdmExtensionType
    string    扩展类型
  [N].operation.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].operation.tenant.securityLevel
    string    安全密级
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
