# Listauthorization

根据对象入参查询数据实体授权记录

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/entity/authorization/find/{{pageSize}}/{{curPage}}`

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
    required    integer    path    当前页
  --pageSize
    required    integer    path    每页大小
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --condition
    optional    string    body    排序字段
  --entityId
    optional    string    body    数据实体ID
  --inherited
    optional    boolean    body    是否查询所有父策略集授权
  --policySetId
    optional    string    body    策略集ID
  --principalId
    optional    string    body    参与者id
  --principalName
    optional    string    body    参与者名称
  --principalType
    optional    string    body    参与者类型
  --sortCondition
    optional    string    body    排序类型
```

## 请求示例

1. 执行 `hcloud IDT Listauthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT Listauthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": "value",
    "entityId": "value",
    "inherited": true,
    "policySetId": "value",
    "principalId": "value",
    "principalName": "value",
    "principalType": "value",
    "sortCondition": "value"
  },
  "path": {
    "appName": "value",
    "curPage": 1,
    "pageSize": 1
  },
  "query": {
    "endIndex": 1,
    "maxPageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

```bash
hcloud IDT Listauthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].conditionGroup
    object    -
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
  [N].entityId
    string    实体ID
  [N].entityName
    string    实体名称
  [N].id
    string    ID
  [N].lastModifiedTime.date
    integer    -
  [N].lastModifiedTime.day
    integer    -
  [N].lastModifiedTime.hours
    integer    -
  [N].lastModifiedTime.minutes
    integer    -
  [N].lastModifiedTime.month
    integer    -
  [N].lastModifiedTime.nanos
    integer    -
  [N].lastModifiedTime.seconds
    integer    -
  [N].lastModifiedTime.time
    integer    -
  [N].lastModifiedTime.timezoneOffset
    integer    -
  [N].lastModifiedTime.year
    integer    -
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].negative
    boolean    不生效
  [N].operationCodes.[N]
    array<string>    操作码表
  [N].operations.[N].code
    string    编码,流水码编码生成器生成,具有唯一性
  [N].operations.[N].createTime.date
    integer    -
  [N].operations.[N].createTime.day
    integer    -
  [N].operations.[N].createTime.hours
    integer    -
  [N].operations.[N].createTime.minutes
    integer    -
  [N].operations.[N].createTime.month
    integer    -
  [N].operations.[N].createTime.nanos
    integer    -
  [N].operations.[N].createTime.seconds
    integer    -
  [N].operations.[N].createTime.time
    integer    -
  [N].operations.[N].createTime.timezoneOffset
    integer    -
  [N].operations.[N].createTime.year
    integer    -
  [N].operations.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].operations.[N].description
    string    描述
  [N].operations.[N].id
    integer    ID
  [N].operations.[N].lastUpdateTime.date
    integer    -
  [N].operations.[N].lastUpdateTime.day
    integer    -
  [N].operations.[N].lastUpdateTime.hours
    integer    -
  [N].operations.[N].lastUpdateTime.minutes
    integer    -
  [N].operations.[N].lastUpdateTime.month
    integer    -
  [N].operations.[N].lastUpdateTime.nanos
    integer    -
  [N].operations.[N].lastUpdateTime.seconds
    integer    -
  [N].operations.[N].lastUpdateTime.time
    integer    -
  [N].operations.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].operations.[N].lastUpdateTime.year
    integer    -
  [N].operations.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].operations.[N].name
    string    名称,具有唯一性
  [N].operations.[N].nameEn
    string    英文名称,具有唯一性
  [N].operations.[N].operations.[N]
    array<string>    此操作包含的操作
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.description
    string    描述
  [N].policySet.descriptionEn
    string    英文描述
  [N].policySet.id
    integer    ID
  [N].policySet.idFullPath
    string    policySet是个树形结构，全路径的目的是方便比较不同policySet的关系;全路径<=>location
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
  [N].policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.name
    string    名称
  [N].policySet.nameEn
    string    英文名称
  [N].policySet.policies.[N].controlledObject.controlledObjectType
    string    -
  [N].policySet.policies.[N].controlledObject.dataEntityId
    integer    -
  [N].policySet.policies.[N].controlledObject.id
    integer    -
  [N].policySet.policies.[N].controlledObject.name
    string    -
  [N].policySet.policies.[N].createTime.date
    integer    -
  [N].policySet.policies.[N].createTime.day
    integer    -
  [N].policySet.policies.[N].createTime.hours
    integer    -
  [N].policySet.policies.[N].createTime.minutes
    integer    -
  [N].policySet.policies.[N].createTime.month
    integer    -
  [N].policySet.policies.[N].createTime.nanos
    integer    -
  [N].policySet.policies.[N].createTime.seconds
    integer    -
  [N].policySet.policies.[N].createTime.time
    integer    -
  [N].policySet.policies.[N].createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].createTime.year
    integer    -
  [N].policySet.policies.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].id
    integer    ID
  [N].policySet.policies.[N].instancePolicy
    boolean    -
  [N].policySet.policies.[N].lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].negative
    boolean    -
  [N].policySet.policies.[N].operationCodes.[N]
    array<string>    -
  [N].policySet.policies.[N].operations.[N].code
    string    编码,流水码编码生成器生成,具有唯一性
  [N].policySet.policies.[N].operations.[N].createTime.date
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.day
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.hours
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.minutes
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.month
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.nanos
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.seconds
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.time
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].operations.[N].createTime.year
    integer    -
  [N].policySet.policies.[N].operations.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].operations.[N].description
    string    描述
  [N].policySet.policies.[N].operations.[N].id
    integer    ID
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].operations.[N].lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].operations.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].operations.[N].name
    string    名称,具有唯一性
  [N].policySet.policies.[N].operations.[N].nameEn
    string    英文名称,具有唯一性
  [N].policySet.policies.[N].operations.[N].operations.[N]
    array<string>    此操作包含的操作
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].createTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].id
    integer    ID
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].operation.code
    string    编码,流水码编码生成器生成,具有唯一性
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.createTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].operation.description
    string    描述
  [N].policySet.policies.[N].permissionAssignments.[N].operation.id
    integer    ID
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].operation.name
    string    名称,具有唯一性
  [N].policySet.policies.[N].permissionAssignments.[N].operation.nameEn
    string    英文名称,具有唯一性
  [N].policySet.policies.[N].permissionAssignments.[N].operation.operations.[N]
    array<string>    此操作包含的操作
  [N].policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.controlledObjectType
    string    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.dataEntityId
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.id
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.controlledObject.name
    string    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.createTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].permission.id
    integer    ID
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.code
    string    编码,流水码编码生成器生成,具有唯一性
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.createTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.description
    string    描述
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.id
    integer    ID
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.name
    string    名称,具有唯一性
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.nameEn
    string    英文名称,具有唯一性
  [N].policySet.policies.[N].permissionAssignments.[N].permission.operation.operations.[N]
    array<string>    此操作包含的操作
  [N].policySet.policies.[N].principal.disableFlag
    boolean    -
  [N].policySet.policies.[N].principal.id
    integer    -
  [N].policySet.policies.[N].principal.name
    string    -
  [N].policySet.policies.[N].principal.nameEn
    string    -
  [N].policySet.policies.[N].principal.principalType
    string    -
  [N].policySet.policies.[N].principal.tenantId
    integer    -
  [N].policySet.policies.[N].principalId
    integer    -
  [N].policySet.policies.[N].principalType
    string    -
  [N].policySet.policies.[N].rules.[N].condition
    object    -
  [N].policySet.policies.[N].rules.[N].createTime.date
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.day
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.hours
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.minutes
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.month
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.nanos
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.seconds
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.time
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].rules.[N].createTime.year
    integer    -
  [N].policySet.policies.[N].rules.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.policies.[N].rules.[N].expression
    string    表达式
  [N].policySet.policies.[N].rules.[N].id
    integer    ID
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.date
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.day
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.hours
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.minutes
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.month
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.nanos
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.seconds
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.time
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].policySet.policies.[N].rules.[N].lastUpdateTime.year
    integer    -
  [N].policySet.policies.[N].rules.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].policySet.tenantId
    integer    租户ID
  [N].principalId
    string    主体ID
  [N].principalName
    string    主体名称
  [N].principalType
    string    主体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
