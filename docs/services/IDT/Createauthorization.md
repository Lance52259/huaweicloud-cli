# Createauthorization

根据对象入参创建数据实体授权记录

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/entity/authorization/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --entityId
    required    string    body    数据实体ID
  --instanceId
    required    string    body    数据实例ID
  --operationCodes.[N]
    required    array<string>    body    操作类型编码
  --principalId
    required    string    body    参与者ID
  --principalType
    required    string    body    参与者类型
```

## 请求示例

1. 执行 `hcloud IDT Createauthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT Createauthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "entityId": "value",
    "instanceId": "value",
    "operationCodes": [
      {}
    ],
    "principalId": "value",
    "principalType": "value"
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT Createauthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  conditionGroup
    object    -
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  entityId
    string    实体ID
  entityName
    string    实体名称
  id
    string    ID
  lastModifiedTime.date
    integer    -
  lastModifiedTime.day
    integer    -
  lastModifiedTime.hours
    integer    -
  lastModifiedTime.minutes
    integer    -
  lastModifiedTime.month
    integer    -
  lastModifiedTime.nanos
    integer    -
  lastModifiedTime.seconds
    integer    -
  lastModifiedTime.time
    integer    -
  lastModifiedTime.timezoneOffset
    integer    -
  lastModifiedTime.year
    integer    -
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  negative
    boolean    不生效
  operationCodes.[N]
    array<string>    操作码表
  operations.[N].code
    string    编码,流水码编码生成器生成,具有唯一性
  operations.[N].createTime.date
    integer    -
  operations.[N].createTime.day
    integer    -
  operations.[N].createTime.hours
    integer    -
  operations.[N].createTime.minutes
    integer    -
  operations.[N].createTime.month
    integer    -
  operations.[N].createTime.nanos
    integer    -
  operations.[N].createTime.seconds
    integer    -
  operations.[N].createTime.time
    integer    -
  operations.[N].createTime.timezoneOffset
    integer    -
  operations.[N].createTime.year
    integer    -
  operations.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  operations.[N].description
    string    描述
  operations.[N].id
    integer    ID
  operations.[N].lastUpdateTime.date
    integer    -
  operations.[N].lastUpdateTime.day
    integer    -
  operations.[N].lastUpdateTime.hours
    integer    -
  operations.[N].lastUpdateTime.minutes
    integer    -
  operations.[N].lastUpdateTime.month
    integer    -
  operations.[N].lastUpdateTime.nanos
    integer    -
  operations.[N].lastUpdateTime.seconds
    integer    -
  operations.[N].lastUpdateTime.time
    integer    -
  operations.[N].lastUpdateTime.timezoneOffset
    integer    -
  operations.[N].lastUpdateTime.year
    integer    -
  operations.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  operations.[N].name
    string    名称,具有唯一性
  operations.[N].nameEn
    string    英文名称,具有唯一性
  operations.[N].operations.[N]
    array<string>    此操作包含的操作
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.description
    string    描述
  policySet.descriptionEn
    string    英文描述
  policySet.id
    integer    ID
  policySet.idFullPath
    string    policySet是个树形结构，全路径的目的是方便比较不同policySet的关系;全路径<=>location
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
  policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.name
    string    名称
  policySet.nameEn
    string    英文名称
  policySet.policies.[N].controlledObject.controlledObjectType
    string    -
  policySet.policies.[N].controlledObject.dataEntityId
    integer    -
  policySet.policies.[N].controlledObject.id
    integer    -
  policySet.policies.[N].controlledObject.name
    string    -
  policySet.policies.[N].createTime.date
    integer    -
  policySet.policies.[N].createTime.day
    integer    -
  policySet.policies.[N].createTime.hours
    integer    -
  policySet.policies.[N].createTime.minutes
    integer    -
  policySet.policies.[N].createTime.month
    integer    -
  policySet.policies.[N].createTime.nanos
    integer    -
  policySet.policies.[N].createTime.seconds
    integer    -
  policySet.policies.[N].createTime.time
    integer    -
  policySet.policies.[N].createTime.timezoneOffset
    integer    -
  policySet.policies.[N].createTime.year
    integer    -
  policySet.policies.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].id
    integer    ID
  policySet.policies.[N].instancePolicy
    boolean    -
  policySet.policies.[N].lastUpdateTime.date
    integer    -
  policySet.policies.[N].lastUpdateTime.day
    integer    -
  policySet.policies.[N].lastUpdateTime.hours
    integer    -
  policySet.policies.[N].lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].lastUpdateTime.month
    integer    -
  policySet.policies.[N].lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].lastUpdateTime.time
    integer    -
  policySet.policies.[N].lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].lastUpdateTime.year
    integer    -
  policySet.policies.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].negative
    boolean    -
  policySet.policies.[N].operationCodes.[N]
    array<string>    -
  policySet.policies.[N].operations.[N].code
    string    编码,流水码编码生成器生成,具有唯一性
  policySet.policies.[N].operations.[N].createTime.date
    integer    -
  policySet.policies.[N].operations.[N].createTime.day
    integer    -
  policySet.policies.[N].operations.[N].createTime.hours
    integer    -
  policySet.policies.[N].operations.[N].createTime.minutes
    integer    -
  policySet.policies.[N].operations.[N].createTime.month
    integer    -
  policySet.policies.[N].operations.[N].createTime.nanos
    integer    -
  policySet.policies.[N].operations.[N].createTime.seconds
    integer    -
  policySet.policies.[N].operations.[N].createTime.time
    integer    -
  policySet.policies.[N].operations.[N].createTime.timezoneOffset
    integer    -
  policySet.policies.[N].operations.[N].createTime.year
    integer    -
  policySet.policies.[N].operations.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].operations.[N].description
    string    描述
  policySet.policies.[N].operations.[N].id
    integer    ID
  policySet.policies.[N].operations.[N].lastUpdateTime.date
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.day
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.hours
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.month
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.time
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].operations.[N].lastUpdateTime.year
    integer    -
  policySet.policies.[N].operations.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].operations.[N].name
    string    名称,具有唯一性
  policySet.policies.[N].operations.[N].nameEn
    string    英文名称,具有唯一性
  policySet.policies.[N].operations.[N].operations.[N]
    array<string>    此操作包含的操作
  policySet.policies.[N].permissionAssignments.[N].createTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].createTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].id
    integer    ID
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].operation.code
    string    编码,流水码编码生成器生成,具有唯一性
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.createTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].operation.description
    string    描述
  policySet.policies.[N].permissionAssignments.[N].operation.id
    integer    ID
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].operation.name
    string    名称,具有唯一性
  policySet.policies.[N].permissionAssignments.[N].operation.nameEn
    string    英文名称,具有唯一性
  policySet.policies.[N].permissionAssignments.[N].operation.operations.[N]
    array<string>    此操作包含的操作
  policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.controlledObjectType
    string    -
  policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.dataEntityId
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.id
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.name
    string    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.createTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].permission.id
    integer    ID
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].permission.operation.code
    string    编码,流水码编码生成器生成,具有唯一性
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].permission.operation.description
    string    描述
  policySet.policies.[N].permissionAssignments.[N].permission.operation.id
    integer    ID
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.date
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.day
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.hours
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.month
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.time
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.year
    integer    -
  policySet.policies.[N].permissionAssignments.[N].permission.operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].permissionAssignments.[N].permission.operation.name
    string    名称,具有唯一性
  policySet.policies.[N].permissionAssignments.[N].permission.operation.nameEn
    string    英文名称,具有唯一性
  policySet.policies.[N].permissionAssignments.[N].permission.operation.operations.[N]
    array<string>    此操作包含的操作
  policySet.policies.[N].principal.disableFlag
    boolean    -
  policySet.policies.[N].principal.id
    integer    -
  policySet.policies.[N].principal.name
    string    -
  policySet.policies.[N].principal.nameEn
    string    -
  policySet.policies.[N].principal.principalType
    string    -
  policySet.policies.[N].principal.tenantId
    integer    -
  policySet.policies.[N].principalId
    integer    -
  policySet.policies.[N].principalType
    string    -
  policySet.policies.[N].rules.[N].condition
    object    -
  policySet.policies.[N].rules.[N].createTime.date
    integer    -
  policySet.policies.[N].rules.[N].createTime.day
    integer    -
  policySet.policies.[N].rules.[N].createTime.hours
    integer    -
  policySet.policies.[N].rules.[N].createTime.minutes
    integer    -
  policySet.policies.[N].rules.[N].createTime.month
    integer    -
  policySet.policies.[N].rules.[N].createTime.nanos
    integer    -
  policySet.policies.[N].rules.[N].createTime.seconds
    integer    -
  policySet.policies.[N].rules.[N].createTime.time
    integer    -
  policySet.policies.[N].rules.[N].createTime.timezoneOffset
    integer    -
  policySet.policies.[N].rules.[N].createTime.year
    integer    -
  policySet.policies.[N].rules.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  policySet.policies.[N].rules.[N].expression
    string    表达式
  policySet.policies.[N].rules.[N].id
    integer    ID
  policySet.policies.[N].rules.[N].lastUpdateTime.date
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.day
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.hours
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.minutes
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.month
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.nanos
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.seconds
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.time
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.timezoneOffset
    integer    -
  policySet.policies.[N].rules.[N].lastUpdateTime.year
    integer    -
  policySet.policies.[N].rules.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  policySet.tenantId
    integer    租户ID
  principalId
    string    主体ID
  principalName
    string    主体名称
  principalType
    string    主体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conditionGroup": {},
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
  "entityId": "string",
  "entityName": "string",
  "id": "string",
  "lastModifiedTime": {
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
  "negative": true,
  "operationCodes": [
    "string"
  ],
  "operations": [
    {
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
      "operations": [
        "string"
      ]
    }
  ],
  "policySet": {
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
    "id": 0,
    "idFullPath": "string",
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
    "parent": null,
    "policies": [
      {
        "controlledObject": {
          "controlledObjectType": "ALL",
          "dataEntityId": 0,
          "id": 0,
          "name": "string"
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
        "id": 0,
        "instancePolicy": true,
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
        "negative": true,
        "operationCodes": [
          "string"
        ],
        "operations": [
          {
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
            "operations": [
              "string"
            ]
          }
        ],
        "permissionAssignments": [
          {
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
            "operation": {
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
              "operations": [
                "string"
              ]
            },
            "permission": {
              "controlledObject": {
                "controlledObjectType": "ALL",
                "dataEntityId": 0,
                "id": 0,
                "name": "string"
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
                "operations": [
                  "string"
                ]
              }
            },
            "policy": null
          }
        ],
        "policySet": null,
        "principal": {
          "disableFlag": true,
          "id": 0,
          "name": "string",
          "nameEn": "string",
          "principalType": "ALL",
          "tenantId": 0
        },
        "principalId": 0,
        "principalType": "ALL",
        "rules": [
          {
            "condition": {},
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
            "expression": "string",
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
            "policy": null
          }
        ]
      }
    ],
    "subPolicySets": [
      null
    ],
    "tenantId": 0
  },
  "principalId": "string",
  "principalName": "string",
  "principalType": "ALL"
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
