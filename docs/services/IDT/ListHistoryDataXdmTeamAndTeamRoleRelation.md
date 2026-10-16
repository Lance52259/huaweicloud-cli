# ListHistoryDataXdmTeamAndTeamRoleRelation

queryHistoryData

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMTeamAndTeamRoleRelation/queryHistoryData`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --curPage
    optional    integer    query    当前页
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --pageSize
    optional    integer    query    每页大小
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --applicationId
    optional    string    body    应用ID
  --params.endLastModifiedTime.date
    optional    integer    body    -
  --params.endLastModifiedTime.hours
    optional    integer    body    -
  --params.endLastModifiedTime.minutes
    optional    integer    body    -
  --params.endLastModifiedTime.month
    optional    integer    body    -
  --params.endLastModifiedTime.nanos
    optional    integer    body    -
  --params.endLastModifiedTime.seconds
    optional    integer    body    -
  --params.endLastModifiedTime.time
    optional    integer    body    -
  --params.endLastModifiedTime.year
    optional    integer    body    -
  --params.id
    optional    integer    body    查询实体对象ID
  --params.rdmVersion
    optional    string    body    查询条件：rdm版本号
  --params.sourceId
    optional    integer    body    关系实体源端ID
  --params.sourceRdmVersion
    optional    string    body    关系实体源端系统版本
  --params.startLastModifiedTime.date
    optional    integer    body    -
  --params.startLastModifiedTime.hours
    optional    integer    body    -
  --params.startLastModifiedTime.minutes
    optional    integer    body    -
  --params.startLastModifiedTime.month
    optional    integer    body    -
  --params.startLastModifiedTime.nanos
    optional    integer    body    -
  --params.startLastModifiedTime.seconds
    optional    integer    body    -
  --params.startLastModifiedTime.time
    optional    integer    body    -
  --params.startLastModifiedTime.year
    optional    integer    body    -
  --params.targetId
    optional    integer    body    关系实体目标端ID
  --params.targetRdmVersion
    optional    string    body    关系实体目标端系统版本
  --params.targetType
    optional    string    body    单边不确定关系的目标端类型
```

## 请求示例

1. 执行 `hcloud IDT ListHistoryDataXdmTeamAndTeamRoleRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListHistoryDataXdmTeamAndTeamRoleRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "endLastModifiedTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "id": 1,
      "rdmVersion": "value",
      "sourceId": 1,
      "sourceRdmVersion": "value",
      "startLastModifiedTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "targetId": 1,
      "targetRdmVersion": "value",
      "targetType": "value"
    }
  },
  "path": {
    "appName": "value"
  },
  "query": {
    "curPage": 1,
    "endIndex": 1,
    "maxPageSize": 1,
    "pageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

```bash
hcloud IDT ListHistoryDataXdmTeamAndTeamRoleRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名称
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].disableFlag
    boolean    失效标识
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].rdmDeleteFlag
    integer    删除标志
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmOperationType
    string    操作类型，用于存储MONGO
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].team.className
    string    类名称
  [N].team.createTime.date
    integer    -
  [N].team.createTime.day
    integer    -
  [N].team.createTime.hours
    integer    -
  [N].team.createTime.minutes
    integer    -
  [N].team.createTime.month
    integer    -
  [N].team.createTime.nanos
    integer    -
  [N].team.createTime.seconds
    integer    -
  [N].team.createTime.time
    integer    -
  [N].team.createTime.timezoneOffset
    integer    -
  [N].team.createTime.year
    integer    -
  [N].team.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].team.description
    string    中文描述
  [N].team.descriptionEn
    string    英文描述
  [N].team.disableFlag
    boolean    失效标识
  [N].team.id
    integer    ID
  [N].team.lastUpdateTime.date
    integer    -
  [N].team.lastUpdateTime.day
    integer    -
  [N].team.lastUpdateTime.hours
    integer    -
  [N].team.lastUpdateTime.minutes
    integer    -
  [N].team.lastUpdateTime.month
    integer    -
  [N].team.lastUpdateTime.nanos
    integer    -
  [N].team.lastUpdateTime.seconds
    integer    -
  [N].team.lastUpdateTime.time
    integer    -
  [N].team.lastUpdateTime.timezoneOffset
    integer    -
  [N].team.lastUpdateTime.year
    integer    -
  [N].team.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].team.name
    string    中文名称
  [N].team.nameEn
    string    英文名称
  [N].team.rdmDeleteFlag
    integer    删除标志
  [N].team.rdmExtensionType
    string    扩展类型
  [N].team.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].team.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].team.tenant.className
    string    类名称
  [N].team.tenant.code
    string    租户编码
  [N].team.tenant.createTime.date
    integer    -
  [N].team.tenant.createTime.day
    integer    -
  [N].team.tenant.createTime.hours
    integer    -
  [N].team.tenant.createTime.minutes
    integer    -
  [N].team.tenant.createTime.month
    integer    -
  [N].team.tenant.createTime.nanos
    integer    -
  [N].team.tenant.createTime.seconds
    integer    -
  [N].team.tenant.createTime.time
    integer    -
  [N].team.tenant.createTime.timezoneOffset
    integer    -
  [N].team.tenant.createTime.year
    integer    -
  [N].team.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].team.tenant.dataSource
    string    租户使用的数据源名称
  [N].team.tenant.description
    string    描述
  [N].team.tenant.disableFlag
    boolean    失效标识
  [N].team.tenant.id
    integer    ID
  [N].team.tenant.kiaguid
    string    KIA密级
  [N].team.tenant.lastUpdateTime.date
    integer    -
  [N].team.tenant.lastUpdateTime.day
    integer    -
  [N].team.tenant.lastUpdateTime.hours
    integer    -
  [N].team.tenant.lastUpdateTime.minutes
    integer    -
  [N].team.tenant.lastUpdateTime.month
    integer    -
  [N].team.tenant.lastUpdateTime.nanos
    integer    -
  [N].team.tenant.lastUpdateTime.seconds
    integer    -
  [N].team.tenant.lastUpdateTime.time
    integer    -
  [N].team.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].team.tenant.lastUpdateTime.year
    integer    -
  [N].team.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].team.tenant.name
    string    名称
  [N].team.tenant.rdmDeleteFlag
    integer    删除标志
  [N].team.tenant.rdmExtensionType
    string    扩展类型
  [N].team.tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].team.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].team.tenant.securityLevel
    string    安全密级
  [N].teamRole.className
    string    类名称
  [N].teamRole.createTime.date
    integer    -
  [N].teamRole.createTime.day
    integer    -
  [N].teamRole.createTime.hours
    integer    -
  [N].teamRole.createTime.minutes
    integer    -
  [N].teamRole.createTime.month
    integer    -
  [N].teamRole.createTime.nanos
    integer    -
  [N].teamRole.createTime.seconds
    integer    -
  [N].teamRole.createTime.time
    integer    -
  [N].teamRole.createTime.timezoneOffset
    integer    -
  [N].teamRole.createTime.year
    integer    -
  [N].teamRole.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].teamRole.description
    string    中文描述
  [N].teamRole.descriptionEn
    string    英文描述
  [N].teamRole.disableFlag
    boolean    失效标识
  [N].teamRole.id
    integer    ID
  [N].teamRole.lastUpdateTime.date
    integer    -
  [N].teamRole.lastUpdateTime.day
    integer    -
  [N].teamRole.lastUpdateTime.hours
    integer    -
  [N].teamRole.lastUpdateTime.minutes
    integer    -
  [N].teamRole.lastUpdateTime.month
    integer    -
  [N].teamRole.lastUpdateTime.nanos
    integer    -
  [N].teamRole.lastUpdateTime.seconds
    integer    -
  [N].teamRole.lastUpdateTime.time
    integer    -
  [N].teamRole.lastUpdateTime.timezoneOffset
    integer    -
  [N].teamRole.lastUpdateTime.year
    integer    -
  [N].teamRole.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].teamRole.name
    string    中文名称
  [N].teamRole.nameEn
    string    英文名称
  [N].teamRole.rdmDeleteFlag
    integer    删除标志
  [N].teamRole.rdmExtensionType
    string    扩展类型
  [N].teamRole.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].teamRole.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].teamRole.tenant.className
    string    类名称
  [N].teamRole.tenant.code
    string    租户编码
  [N].teamRole.tenant.createTime.date
    integer    -
  [N].teamRole.tenant.createTime.day
    integer    -
  [N].teamRole.tenant.createTime.hours
    integer    -
  [N].teamRole.tenant.createTime.minutes
    integer    -
  [N].teamRole.tenant.createTime.month
    integer    -
  [N].teamRole.tenant.createTime.nanos
    integer    -
  [N].teamRole.tenant.createTime.seconds
    integer    -
  [N].teamRole.tenant.createTime.time
    integer    -
  [N].teamRole.tenant.createTime.timezoneOffset
    integer    -
  [N].teamRole.tenant.createTime.year
    integer    -
  [N].teamRole.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].teamRole.tenant.dataSource
    string    租户使用的数据源名称
  [N].teamRole.tenant.description
    string    描述
  [N].teamRole.tenant.disableFlag
    boolean    失效标识
  [N].teamRole.tenant.id
    integer    ID
  [N].teamRole.tenant.kiaguid
    string    KIA密级
  [N].teamRole.tenant.lastUpdateTime.date
    integer    -
  [N].teamRole.tenant.lastUpdateTime.day
    integer    -
  [N].teamRole.tenant.lastUpdateTime.hours
    integer    -
  [N].teamRole.tenant.lastUpdateTime.minutes
    integer    -
  [N].teamRole.tenant.lastUpdateTime.month
    integer    -
  [N].teamRole.tenant.lastUpdateTime.nanos
    integer    -
  [N].teamRole.tenant.lastUpdateTime.seconds
    integer    -
  [N].teamRole.tenant.lastUpdateTime.time
    integer    -
  [N].teamRole.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].teamRole.tenant.lastUpdateTime.year
    integer    -
  [N].teamRole.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].teamRole.tenant.name
    string    名称
  [N].teamRole.tenant.rdmDeleteFlag
    integer    删除标志
  [N].teamRole.tenant.rdmExtensionType
    string    扩展类型
  [N].teamRole.tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].teamRole.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].teamRole.tenant.securityLevel
    string    安全密级
  [N].teamRole.virtualRole
    boolean    虚拟角色
  [N].tenant.className
    string    类名称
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].tenant.name
    string    名称
  [N].tenant.rdmDeleteFlag
    integer    删除标志
  [N].tenant.rdmExtensionType
    string    扩展类型
  [N].tenant.rdmOperationType
    string    操作类型，用于存储MONGO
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
    "rdmOperationType": "CASCADE",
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
      "rdmOperationType": "CASCADE",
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
        "rdmOperationType": "CASCADE",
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
      "rdmOperationType": "CASCADE",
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
        "rdmOperationType": "CASCADE",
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
      "rdmOperationType": "CASCADE",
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
