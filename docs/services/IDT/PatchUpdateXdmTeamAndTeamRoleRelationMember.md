# PatchUpdateXdmTeamAndTeamRoleRelationMember

batchUpdate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMTeamAndTeamRoleRelationMember/batchUpdate`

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
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. 执行 `hcloud IDT PatchUpdateXdmTeamAndTeamRoleRelationMember --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchUpdateXdmTeamAndTeamRoleRelationMember --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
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
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "value"
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchUpdateXdmTeamAndTeamRoleRelationMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  [N].description
    string    实体描述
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
  [N].name
    string    实体姓名
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.className
    string    类名
  [N].source.createTime.date
    integer    -
  [N].source.createTime.day
    integer    -
  [N].source.createTime.hours
    integer    -
  [N].source.createTime.minutes
    integer    -
  [N].source.createTime.month
    integer    -
  [N].source.createTime.nanos
    integer    -
  [N].source.createTime.seconds
    integer    -
  [N].source.createTime.time
    integer    -
  [N].source.createTime.timezoneOffset
    integer    -
  [N].source.createTime.year
    integer    -
  [N].source.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.disableFlag
    boolean    失效标识
  [N].source.id
    integer    ID
  [N].source.lastUpdateTime.date
    integer    -
  [N].source.lastUpdateTime.day
    integer    -
  [N].source.lastUpdateTime.hours
    integer    -
  [N].source.lastUpdateTime.minutes
    integer    -
  [N].source.lastUpdateTime.month
    integer    -
  [N].source.lastUpdateTime.nanos
    integer    -
  [N].source.lastUpdateTime.seconds
    integer    -
  [N].source.lastUpdateTime.time
    integer    -
  [N].source.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lastUpdateTime.year
    integer    -
  [N].source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.rdmDeleteFlag
    integer    是否删除标识
  [N].source.rdmExtensionType
    string    扩展类型
  [N].source.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.team.className
    string    类名
  [N].source.team.createTime.date
    integer    -
  [N].source.team.createTime.day
    integer    -
  [N].source.team.createTime.hours
    integer    -
  [N].source.team.createTime.minutes
    integer    -
  [N].source.team.createTime.month
    integer    -
  [N].source.team.createTime.nanos
    integer    -
  [N].source.team.createTime.seconds
    integer    -
  [N].source.team.createTime.time
    integer    -
  [N].source.team.createTime.timezoneOffset
    integer    -
  [N].source.team.createTime.year
    integer    -
  [N].source.team.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.team.description
    string    中文描述
  [N].source.team.descriptionEn
    string    英文描述
  [N].source.team.disableFlag
    boolean    失效标识
  [N].source.team.id
    integer    ID
  [N].source.team.lastUpdateTime.date
    integer    -
  [N].source.team.lastUpdateTime.day
    integer    -
  [N].source.team.lastUpdateTime.hours
    integer    -
  [N].source.team.lastUpdateTime.minutes
    integer    -
  [N].source.team.lastUpdateTime.month
    integer    -
  [N].source.team.lastUpdateTime.nanos
    integer    -
  [N].source.team.lastUpdateTime.seconds
    integer    -
  [N].source.team.lastUpdateTime.time
    integer    -
  [N].source.team.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.team.lastUpdateTime.year
    integer    -
  [N].source.team.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.team.name
    string    中文名称
  [N].source.team.nameEn
    string    英文名称
  [N].source.team.rdmDeleteFlag
    integer    是否删除标识
  [N].source.team.rdmExtensionType
    string    扩展类型
  [N].source.team.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.team.tenant.className
    string    类名
  [N].source.team.tenant.code
    string    租户编码
  [N].source.team.tenant.createTime.date
    integer    -
  [N].source.team.tenant.createTime.day
    integer    -
  [N].source.team.tenant.createTime.hours
    integer    -
  [N].source.team.tenant.createTime.minutes
    integer    -
  [N].source.team.tenant.createTime.month
    integer    -
  [N].source.team.tenant.createTime.nanos
    integer    -
  [N].source.team.tenant.createTime.seconds
    integer    -
  [N].source.team.tenant.createTime.time
    integer    -
  [N].source.team.tenant.createTime.timezoneOffset
    integer    -
  [N].source.team.tenant.createTime.year
    integer    -
  [N].source.team.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.team.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.team.tenant.description
    string    描述
  [N].source.team.tenant.disableFlag
    boolean    失效标识
  [N].source.team.tenant.id
    integer    ID
  [N].source.team.tenant.kiaguid
    string    KIA密级
  [N].source.team.tenant.lastUpdateTime.date
    integer    -
  [N].source.team.tenant.lastUpdateTime.day
    integer    -
  [N].source.team.tenant.lastUpdateTime.hours
    integer    -
  [N].source.team.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.team.tenant.lastUpdateTime.month
    integer    -
  [N].source.team.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.team.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.team.tenant.lastUpdateTime.time
    integer    -
  [N].source.team.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.team.tenant.lastUpdateTime.year
    integer    -
  [N].source.team.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.team.tenant.name
    string    名称
  [N].source.team.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.team.tenant.rdmExtensionType
    string    扩展类型
  [N].source.team.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.team.tenant.securityLevel
    string    安全密级
  [N].source.teamRole.className
    string    类名
  [N].source.teamRole.createTime.date
    integer    -
  [N].source.teamRole.createTime.day
    integer    -
  [N].source.teamRole.createTime.hours
    integer    -
  [N].source.teamRole.createTime.minutes
    integer    -
  [N].source.teamRole.createTime.month
    integer    -
  [N].source.teamRole.createTime.nanos
    integer    -
  [N].source.teamRole.createTime.seconds
    integer    -
  [N].source.teamRole.createTime.time
    integer    -
  [N].source.teamRole.createTime.timezoneOffset
    integer    -
  [N].source.teamRole.createTime.year
    integer    -
  [N].source.teamRole.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.teamRole.description
    string    中文描述
  [N].source.teamRole.descriptionEn
    string    英文描述
  [N].source.teamRole.disableFlag
    boolean    失效标识
  [N].source.teamRole.id
    integer    ID
  [N].source.teamRole.lastUpdateTime.date
    integer    -
  [N].source.teamRole.lastUpdateTime.day
    integer    -
  [N].source.teamRole.lastUpdateTime.hours
    integer    -
  [N].source.teamRole.lastUpdateTime.minutes
    integer    -
  [N].source.teamRole.lastUpdateTime.month
    integer    -
  [N].source.teamRole.lastUpdateTime.nanos
    integer    -
  [N].source.teamRole.lastUpdateTime.seconds
    integer    -
  [N].source.teamRole.lastUpdateTime.time
    integer    -
  [N].source.teamRole.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.teamRole.lastUpdateTime.year
    integer    -
  [N].source.teamRole.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.teamRole.name
    string    中文名称
  [N].source.teamRole.nameEn
    string    英文名称
  [N].source.teamRole.rdmDeleteFlag
    integer    是否删除标识
  [N].source.teamRole.rdmExtensionType
    string    扩展类型
  [N].source.teamRole.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.teamRole.tenant.className
    string    类名
  [N].source.teamRole.tenant.code
    string    租户编码
  [N].source.teamRole.tenant.createTime.date
    integer    -
  [N].source.teamRole.tenant.createTime.day
    integer    -
  [N].source.teamRole.tenant.createTime.hours
    integer    -
  [N].source.teamRole.tenant.createTime.minutes
    integer    -
  [N].source.teamRole.tenant.createTime.month
    integer    -
  [N].source.teamRole.tenant.createTime.nanos
    integer    -
  [N].source.teamRole.tenant.createTime.seconds
    integer    -
  [N].source.teamRole.tenant.createTime.time
    integer    -
  [N].source.teamRole.tenant.createTime.timezoneOffset
    integer    -
  [N].source.teamRole.tenant.createTime.year
    integer    -
  [N].source.teamRole.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.teamRole.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.teamRole.tenant.description
    string    描述
  [N].source.teamRole.tenant.disableFlag
    boolean    失效标识
  [N].source.teamRole.tenant.id
    integer    ID
  [N].source.teamRole.tenant.kiaguid
    string    KIA密级
  [N].source.teamRole.tenant.lastUpdateTime.date
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.day
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.hours
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.month
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.time
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.teamRole.tenant.lastUpdateTime.year
    integer    -
  [N].source.teamRole.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.teamRole.tenant.name
    string    名称
  [N].source.teamRole.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.teamRole.tenant.rdmExtensionType
    string    扩展类型
  [N].source.teamRole.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.teamRole.tenant.securityLevel
    string    安全密级
  [N].source.teamRole.virtualRole
    boolean    虚拟角色
  [N].source.tenant.className
    string    类名
  [N].source.tenant.code
    string    租户编码
  [N].source.tenant.createTime.date
    integer    -
  [N].source.tenant.createTime.day
    integer    -
  [N].source.tenant.createTime.hours
    integer    -
  [N].source.tenant.createTime.minutes
    integer    -
  [N].source.tenant.createTime.month
    integer    -
  [N].source.tenant.createTime.nanos
    integer    -
  [N].source.tenant.createTime.seconds
    integer    -
  [N].source.tenant.createTime.time
    integer    -
  [N].source.tenant.createTime.timezoneOffset
    integer    -
  [N].source.tenant.createTime.year
    integer    -
  [N].source.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.tenant.description
    string    描述
  [N].source.tenant.disableFlag
    boolean    失效标识
  [N].source.tenant.id
    integer    ID
  [N].source.tenant.kiaguid
    string    KIA密级
  [N].source.tenant.lastUpdateTime.date
    integer    -
  [N].source.tenant.lastUpdateTime.day
    integer    -
  [N].source.tenant.lastUpdateTime.hours
    integer    -
  [N].source.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.tenant.lastUpdateTime.month
    integer    -
  [N].source.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.tenant.lastUpdateTime.time
    integer    -
  [N].source.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.tenant.lastUpdateTime.year
    integer    -
  [N].source.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.tenant.name
    string    名称
  [N].source.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.tenant.rdmExtensionType
    string    扩展类型
  [N].source.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.tenant.securityLevel
    string    安全密级
  [N].target.className
    string    类名
  [N].target.createTime.date
    integer    -
  [N].target.createTime.day
    integer    -
  [N].target.createTime.hours
    integer    -
  [N].target.createTime.minutes
    integer    -
  [N].target.createTime.month
    integer    -
  [N].target.createTime.nanos
    integer    -
  [N].target.createTime.seconds
    integer    -
  [N].target.createTime.time
    integer    -
  [N].target.createTime.timezoneOffset
    integer    -
  [N].target.createTime.year
    integer    -
  [N].target.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.id
    integer    ID
  [N].target.lastUpdateTime.date
    integer    -
  [N].target.lastUpdateTime.day
    integer    -
  [N].target.lastUpdateTime.hours
    integer    -
  [N].target.lastUpdateTime.minutes
    integer    -
  [N].target.lastUpdateTime.month
    integer    -
  [N].target.lastUpdateTime.nanos
    integer    -
  [N].target.lastUpdateTime.seconds
    integer    -
  [N].target.lastUpdateTime.time
    integer    -
  [N].target.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.lastUpdateTime.year
    integer    -
  [N].target.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.rdmDeleteFlag
    integer    是否删除标识
  [N].target.rdmExtensionType
    string    扩展类型
  [N].target.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.className
    string    类名
  [N].target.tenant.code
    string    租户编码
  [N].target.tenant.createTime.date
    integer    -
  [N].target.tenant.createTime.day
    integer    -
  [N].target.tenant.createTime.hours
    integer    -
  [N].target.tenant.createTime.minutes
    integer    -
  [N].target.tenant.createTime.month
    integer    -
  [N].target.tenant.createTime.nanos
    integer    -
  [N].target.tenant.createTime.seconds
    integer    -
  [N].target.tenant.createTime.time
    integer    -
  [N].target.tenant.createTime.timezoneOffset
    integer    -
  [N].target.tenant.createTime.year
    integer    -
  [N].target.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.tenant.dataSource
    string    租户使用的数据源名称
  [N].target.tenant.description
    string    描述
  [N].target.tenant.disableFlag
    boolean    失效标识
  [N].target.tenant.id
    integer    ID
  [N].target.tenant.kiaguid
    string    KIA密级
  [N].target.tenant.lastUpdateTime.date
    integer    -
  [N].target.tenant.lastUpdateTime.day
    integer    -
  [N].target.tenant.lastUpdateTime.hours
    integer    -
  [N].target.tenant.lastUpdateTime.minutes
    integer    -
  [N].target.tenant.lastUpdateTime.month
    integer    -
  [N].target.tenant.lastUpdateTime.nanos
    integer    -
  [N].target.tenant.lastUpdateTime.seconds
    integer    -
  [N].target.tenant.lastUpdateTime.time
    integer    -
  [N].target.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.tenant.lastUpdateTime.year
    integer    -
  [N].target.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.tenant.name
    string    名称
  [N].target.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].target.tenant.rdmExtensionType
    string    扩展类型
  [N].target.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.securityLevel
    string    安全密级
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
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "source": {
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
    },
    "target": {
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
