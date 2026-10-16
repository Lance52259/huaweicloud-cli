# CreateXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMTeamAndTeamRoleRelation/create`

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
  --params.disableFlag
    optional    boolean    body    失效标识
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
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.team.clazz
    optional    string    body    类名称
  --params.team.id
    optional    integer    body    ID
  --params.teamRole.clazz
    optional    string    body    类名称
  --params.teamRole.id
    optional    integer    body    ID
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT CreateXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation --skeleton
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
      "disableFlag": true,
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
      "rdmExtensionType": "value",
      "team": {
        "clazz": "value",
        "id": 1
      },
      "teamRole": {
        "clazz": "value",
        "id": 1
      },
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
hcloud IDT CreateXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation --cli-profile=profileName --cli-jsonInput=request.json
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
  disableFlag
    boolean    失效标识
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
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  team.className
    string    类名
  team.createTime.date
    integer    -
  team.createTime.day
    integer    -
  team.createTime.hours
    integer    -
  team.createTime.minutes
    integer    -
  team.createTime.month
    integer    -
  team.createTime.nanos
    integer    -
  team.createTime.seconds
    integer    -
  team.createTime.time
    integer    -
  team.createTime.timezoneOffset
    integer    -
  team.createTime.year
    integer    -
  team.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  team.description
    string    中文描述
  team.descriptionEn
    string    英文描述
  team.disableFlag
    boolean    失效标识
  team.id
    integer    ID
  team.lastUpdateTime.date
    integer    -
  team.lastUpdateTime.day
    integer    -
  team.lastUpdateTime.hours
    integer    -
  team.lastUpdateTime.minutes
    integer    -
  team.lastUpdateTime.month
    integer    -
  team.lastUpdateTime.nanos
    integer    -
  team.lastUpdateTime.seconds
    integer    -
  team.lastUpdateTime.time
    integer    -
  team.lastUpdateTime.timezoneOffset
    integer    -
  team.lastUpdateTime.year
    integer    -
  team.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  team.name
    string    中文名称
  team.nameEn
    string    英文名称
  team.rdmDeleteFlag
    integer    是否删除标识
  team.rdmExtensionType
    string    扩展类型
  team.rdmVersion
    integer    系统版本，用于存储MONGO
  team.tenant.className
    string    类名
  team.tenant.code
    string    租户编码
  team.tenant.createTime.date
    integer    -
  team.tenant.createTime.day
    integer    -
  team.tenant.createTime.hours
    integer    -
  team.tenant.createTime.minutes
    integer    -
  team.tenant.createTime.month
    integer    -
  team.tenant.createTime.nanos
    integer    -
  team.tenant.createTime.seconds
    integer    -
  team.tenant.createTime.time
    integer    -
  team.tenant.createTime.timezoneOffset
    integer    -
  team.tenant.createTime.year
    integer    -
  team.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  team.tenant.dataSource
    string    租户使用的数据源名称
  team.tenant.description
    string    描述
  team.tenant.disableFlag
    boolean    失效标识
  team.tenant.id
    integer    ID
  team.tenant.kiaguid
    string    KIA密级
  team.tenant.lastUpdateTime.date
    integer    -
  team.tenant.lastUpdateTime.day
    integer    -
  team.tenant.lastUpdateTime.hours
    integer    -
  team.tenant.lastUpdateTime.minutes
    integer    -
  team.tenant.lastUpdateTime.month
    integer    -
  team.tenant.lastUpdateTime.nanos
    integer    -
  team.tenant.lastUpdateTime.seconds
    integer    -
  team.tenant.lastUpdateTime.time
    integer    -
  team.tenant.lastUpdateTime.timezoneOffset
    integer    -
  team.tenant.lastUpdateTime.year
    integer    -
  team.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  team.tenant.name
    string    名称
  team.tenant.rdmDeleteFlag
    integer    是否删除标识
  team.tenant.rdmExtensionType
    string    扩展类型
  team.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  team.tenant.securityLevel
    string    安全密级
  teamRole.className
    string    类名
  teamRole.createTime.date
    integer    -
  teamRole.createTime.day
    integer    -
  teamRole.createTime.hours
    integer    -
  teamRole.createTime.minutes
    integer    -
  teamRole.createTime.month
    integer    -
  teamRole.createTime.nanos
    integer    -
  teamRole.createTime.seconds
    integer    -
  teamRole.createTime.time
    integer    -
  teamRole.createTime.timezoneOffset
    integer    -
  teamRole.createTime.year
    integer    -
  teamRole.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  teamRole.description
    string    中文描述
  teamRole.descriptionEn
    string    英文描述
  teamRole.disableFlag
    boolean    失效标识
  teamRole.id
    integer    ID
  teamRole.lastUpdateTime.date
    integer    -
  teamRole.lastUpdateTime.day
    integer    -
  teamRole.lastUpdateTime.hours
    integer    -
  teamRole.lastUpdateTime.minutes
    integer    -
  teamRole.lastUpdateTime.month
    integer    -
  teamRole.lastUpdateTime.nanos
    integer    -
  teamRole.lastUpdateTime.seconds
    integer    -
  teamRole.lastUpdateTime.time
    integer    -
  teamRole.lastUpdateTime.timezoneOffset
    integer    -
  teamRole.lastUpdateTime.year
    integer    -
  teamRole.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  teamRole.name
    string    中文名称
  teamRole.nameEn
    string    英文名称
  teamRole.rdmDeleteFlag
    integer    是否删除标识
  teamRole.rdmExtensionType
    string    扩展类型
  teamRole.rdmVersion
    integer    系统版本，用于存储MONGO
  teamRole.tenant.className
    string    类名
  teamRole.tenant.code
    string    租户编码
  teamRole.tenant.createTime.date
    integer    -
  teamRole.tenant.createTime.day
    integer    -
  teamRole.tenant.createTime.hours
    integer    -
  teamRole.tenant.createTime.minutes
    integer    -
  teamRole.tenant.createTime.month
    integer    -
  teamRole.tenant.createTime.nanos
    integer    -
  teamRole.tenant.createTime.seconds
    integer    -
  teamRole.tenant.createTime.time
    integer    -
  teamRole.tenant.createTime.timezoneOffset
    integer    -
  teamRole.tenant.createTime.year
    integer    -
  teamRole.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  teamRole.tenant.dataSource
    string    租户使用的数据源名称
  teamRole.tenant.description
    string    描述
  teamRole.tenant.disableFlag
    boolean    失效标识
  teamRole.tenant.id
    integer    ID
  teamRole.tenant.kiaguid
    string    KIA密级
  teamRole.tenant.lastUpdateTime.date
    integer    -
  teamRole.tenant.lastUpdateTime.day
    integer    -
  teamRole.tenant.lastUpdateTime.hours
    integer    -
  teamRole.tenant.lastUpdateTime.minutes
    integer    -
  teamRole.tenant.lastUpdateTime.month
    integer    -
  teamRole.tenant.lastUpdateTime.nanos
    integer    -
  teamRole.tenant.lastUpdateTime.seconds
    integer    -
  teamRole.tenant.lastUpdateTime.time
    integer    -
  teamRole.tenant.lastUpdateTime.timezoneOffset
    integer    -
  teamRole.tenant.lastUpdateTime.year
    integer    -
  teamRole.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  teamRole.tenant.name
    string    名称
  teamRole.tenant.rdmDeleteFlag
    integer    是否删除标识
  teamRole.tenant.rdmExtensionType
    string    扩展类型
  teamRole.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  teamRole.tenant.securityLevel
    string    安全密级
  teamRole.virtualRole
    boolean    虚拟角色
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
  "disableFlag": false,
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
  "team": {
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
  "teamRole": {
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
    },
    "virtualRole": false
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
