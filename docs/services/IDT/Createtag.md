# Createtag

根据对象入参创建实例数据

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/tag/create`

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
    optional    string    body    创建者
  --params.description
    optional    string    body    注释
  --params.groupId
    optional    integer    body    分组ID
  --params.id
    optional    integer    body    ID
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
  --params.modifier
    optional    string    body    修改人
  --params.name
    optional    string    body    名称
  --params.nameCn
    optional    string    body    中文名称
  --params.nameEn
    optional    string    body    英文名称
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.securityLevel
    optional    string    body    安全级别
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
  --params.type.cnName
    optional    string    body    -
  --params.type.code
    optional    string    body    -
  --params.type.enName
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud IDT Createtag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT Createtag --skeleton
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
      "description": "value",
      "groupId": 1,
      "id": 1,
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
      "modifier": "value",
      "name": "value",
      "nameCn": "value",
      "nameEn": "value",
      "rdmExtensionType": "value",
      "securityLevel": "value",
      "tenant": {
        "clazz": "value",
        "id": 1
      },
      "type": {
        "cnName": "value",
        "code": "value",
        "enName": "value"
      }
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT Createtag --cli-profile=profileName --cli-jsonInput=request.json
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
    string    描述
  group.className
    string    类名
  group.color.alias
    string    -
  group.color.cnName
    string    -
  group.color.code
    string    -
  group.color.enName
    string    -
  group.createTime.date
    integer    -
  group.createTime.day
    integer    -
  group.createTime.hours
    integer    -
  group.createTime.minutes
    integer    -
  group.createTime.month
    integer    -
  group.createTime.nanos
    integer    -
  group.createTime.seconds
    integer    -
  group.createTime.time
    integer    -
  group.createTime.timezoneOffset
    integer    -
  group.createTime.year
    integer    -
  group.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  group.description
    string    描述
  group.fullPath
    string    用于存储当前节点全路径
  group.id
    integer    ID
  group.kiaguid
    string    KIA密级
  group.lastUpdateTime.date
    integer    -
  group.lastUpdateTime.day
    integer    -
  group.lastUpdateTime.hours
    integer    -
  group.lastUpdateTime.minutes
    integer    -
  group.lastUpdateTime.month
    integer    -
  group.lastUpdateTime.nanos
    integer    -
  group.lastUpdateTime.seconds
    integer    -
  group.lastUpdateTime.time
    integer    -
  group.lastUpdateTime.timezoneOffset
    integer    -
  group.lastUpdateTime.year
    integer    -
  group.leafFlag
    boolean    是否叶子节点
  group.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  group.name
    string    名称
  group.nameCn
    string    中文名称
  group.nameEn
    string    英文名称
  group.parentNode.clazz
    string    类名称
  group.parentNode.id
    integer    ID
  group.rawFullPath
    string    用于存储当前节点原始全路径
  group.rdmDeleteFlag
    integer    是否删除标识
  group.rdmExtensionType
    string    扩展类型
  group.rdmVersion
    integer    系统版本，用于存储MONGO
  group.rootNode.clazz
    string    类名称
  group.rootNode.id
    integer    ID
  group.securityLevel
    string    安全密级
  group.tenant.className
    string    类名
  group.tenant.code
    string    租户编码
  group.tenant.createTime.date
    integer    -
  group.tenant.createTime.day
    integer    -
  group.tenant.createTime.hours
    integer    -
  group.tenant.createTime.minutes
    integer    -
  group.tenant.createTime.month
    integer    -
  group.tenant.createTime.nanos
    integer    -
  group.tenant.createTime.seconds
    integer    -
  group.tenant.createTime.time
    integer    -
  group.tenant.createTime.timezoneOffset
    integer    -
  group.tenant.createTime.year
    integer    -
  group.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  group.tenant.dataSource
    string    租户使用的数据源名称
  group.tenant.description
    string    描述
  group.tenant.disableFlag
    boolean    失效标识
  group.tenant.id
    integer    ID
  group.tenant.kiaguid
    string    KIA密级
  group.tenant.lastUpdateTime.date
    integer    -
  group.tenant.lastUpdateTime.day
    integer    -
  group.tenant.lastUpdateTime.hours
    integer    -
  group.tenant.lastUpdateTime.minutes
    integer    -
  group.tenant.lastUpdateTime.month
    integer    -
  group.tenant.lastUpdateTime.nanos
    integer    -
  group.tenant.lastUpdateTime.seconds
    integer    -
  group.tenant.lastUpdateTime.time
    integer    -
  group.tenant.lastUpdateTime.timezoneOffset
    integer    -
  group.tenant.lastUpdateTime.year
    integer    -
  group.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  group.tenant.name
    string    名称
  group.tenant.rdmDeleteFlag
    integer    是否删除标识
  group.tenant.rdmExtensionType
    string    扩展类型
  group.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  group.tenant.securityLevel
    string    安全密级
  id
    integer    ID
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
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameCn
    string    中文名称
  nameEn
    string    英文名称
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  securityLevel
    string    安全密级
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
  type.alias
    string    -
  type.cnName
    string    -
  type.code
    string    -
  type.enName
    string    -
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
  "group": {
    "className": "string",
    "color": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    },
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
    "fullPath": "string",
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
    "leafFlag": true,
    "modifier": "string",
    "name": "string",
    "nameCn": "string",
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
    }
  },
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
  "nameCn": "string",
  "nameEn": "string",
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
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
  "type": {
    "alias": "string",
    "cnName": "string",
    "code": "string",
    "enName": "string"
  }
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
