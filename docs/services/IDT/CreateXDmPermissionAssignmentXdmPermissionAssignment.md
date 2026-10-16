# CreateXDmPermissionAssignmentXdmPermissionAssignment

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPermissionAssignment/create`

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
  --params.permission.clazz
    optional    string    body    类名称
  --params.permission.id
    optional    integer    body    ID
  --params.policy.clazz
    optional    string    body    类名称
  --params.policy.id
    optional    integer    body    ID
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT CreateXDmPermissionAssignmentXdmPermissionAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateXDmPermissionAssignmentXdmPermissionAssignment --skeleton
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
      "permission": {
        "clazz": "value",
        "id": 1
      },
      "policy": {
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
hcloud IDT CreateXDmPermissionAssignmentXdmPermissionAssignment --cli-profile=profileName --cli-jsonInput=request.json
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
  permission.className
    string    类名
  permission.controlledObjectId
    integer    控制对象的id
  permission.controlledObjectName
    string    控制对象的名称
  permission.controlledObjectType
    string    控制类型
  permission.createTime.date
    integer    -
  permission.createTime.day
    integer    -
  permission.createTime.hours
    integer    -
  permission.createTime.minutes
    integer    -
  permission.createTime.month
    integer    -
  permission.createTime.nanos
    integer    -
  permission.createTime.seconds
    integer    -
  permission.createTime.time
    integer    -
  permission.createTime.timezoneOffset
    integer    -
  permission.createTime.year
    integer    -
  permission.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  permission.dataEntityId
    integer    数据实体id
  permission.id
    integer    ID
  permission.lastUpdateTime.date
    integer    -
  permission.lastUpdateTime.day
    integer    -
  permission.lastUpdateTime.hours
    integer    -
  permission.lastUpdateTime.minutes
    integer    -
  permission.lastUpdateTime.month
    integer    -
  permission.lastUpdateTime.nanos
    integer    -
  permission.lastUpdateTime.seconds
    integer    -
  permission.lastUpdateTime.time
    integer    -
  permission.lastUpdateTime.timezoneOffset
    integer    -
  permission.lastUpdateTime.year
    integer    -
  permission.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  permission.operation.className
    string    类名
  permission.operation.code
    string    流水码
  permission.operation.createTime.date
    integer    -
  permission.operation.createTime.day
    integer    -
  permission.operation.createTime.hours
    integer    -
  permission.operation.createTime.minutes
    integer    -
  permission.operation.createTime.month
    integer    -
  permission.operation.createTime.nanos
    integer    -
  permission.operation.createTime.seconds
    integer    -
  permission.operation.createTime.time
    integer    -
  permission.operation.createTime.timezoneOffset
    integer    -
  permission.operation.createTime.year
    integer    -
  permission.operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  permission.operation.description
    string    描述
  permission.operation.id
    integer    ID
  permission.operation.lastUpdateTime.date
    integer    -
  permission.operation.lastUpdateTime.day
    integer    -
  permission.operation.lastUpdateTime.hours
    integer    -
  permission.operation.lastUpdateTime.minutes
    integer    -
  permission.operation.lastUpdateTime.month
    integer    -
  permission.operation.lastUpdateTime.nanos
    integer    -
  permission.operation.lastUpdateTime.seconds
    integer    -
  permission.operation.lastUpdateTime.time
    integer    -
  permission.operation.lastUpdateTime.timezoneOffset
    integer    -
  permission.operation.lastUpdateTime.year
    integer    -
  permission.operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  permission.operation.name
    string    中文名称
  permission.operation.nameEn
    string    英文名称
  permission.operation.rdmDeleteFlag
    integer    是否删除标识
  permission.operation.rdmExtensionType
    string    扩展类型
  permission.operation.rdmVersion
    integer    系统版本，用于存储MONGO
  permission.operation.tenant.className
    string    类名
  permission.operation.tenant.code
    string    租户编码
  permission.operation.tenant.createTime.date
    integer    -
  permission.operation.tenant.createTime.day
    integer    -
  permission.operation.tenant.createTime.hours
    integer    -
  permission.operation.tenant.createTime.minutes
    integer    -
  permission.operation.tenant.createTime.month
    integer    -
  permission.operation.tenant.createTime.nanos
    integer    -
  permission.operation.tenant.createTime.seconds
    integer    -
  permission.operation.tenant.createTime.time
    integer    -
  permission.operation.tenant.createTime.timezoneOffset
    integer    -
  permission.operation.tenant.createTime.year
    integer    -
  permission.operation.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  permission.operation.tenant.dataSource
    string    租户使用的数据源名称
  permission.operation.tenant.description
    string    描述
  permission.operation.tenant.disableFlag
    boolean    失效标识
  permission.operation.tenant.id
    integer    ID
  permission.operation.tenant.kiaguid
    string    KIA密级
  permission.operation.tenant.lastUpdateTime.date
    integer    -
  permission.operation.tenant.lastUpdateTime.day
    integer    -
  permission.operation.tenant.lastUpdateTime.hours
    integer    -
  permission.operation.tenant.lastUpdateTime.minutes
    integer    -
  permission.operation.tenant.lastUpdateTime.month
    integer    -
  permission.operation.tenant.lastUpdateTime.nanos
    integer    -
  permission.operation.tenant.lastUpdateTime.seconds
    integer    -
  permission.operation.tenant.lastUpdateTime.time
    integer    -
  permission.operation.tenant.lastUpdateTime.timezoneOffset
    integer    -
  permission.operation.tenant.lastUpdateTime.year
    integer    -
  permission.operation.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  permission.operation.tenant.name
    string    名称
  permission.operation.tenant.rdmDeleteFlag
    integer    是否删除标识
  permission.operation.tenant.rdmExtensionType
    string    扩展类型
  permission.operation.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  permission.operation.tenant.securityLevel
    string    安全密级
  permission.rdmDeleteFlag
    integer    是否删除标识
  permission.rdmExtensionType
    string    扩展类型
  permission.rdmVersion
    integer    系统版本，用于存储MONGO
  permission.tenant.className
    string    类名
  permission.tenant.code
    string    租户编码
  permission.tenant.createTime.date
    integer    -
  permission.tenant.createTime.day
    integer    -
  permission.tenant.createTime.hours
    integer    -
  permission.tenant.createTime.minutes
    integer    -
  permission.tenant.createTime.month
    integer    -
  permission.tenant.createTime.nanos
    integer    -
  permission.tenant.createTime.seconds
    integer    -
  permission.tenant.createTime.time
    integer    -
  permission.tenant.createTime.timezoneOffset
    integer    -
  permission.tenant.createTime.year
    integer    -
  permission.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  permission.tenant.dataSource
    string    租户使用的数据源名称
  permission.tenant.description
    string    描述
  permission.tenant.disableFlag
    boolean    失效标识
  permission.tenant.id
    integer    ID
  permission.tenant.kiaguid
    string    KIA密级
  permission.tenant.lastUpdateTime.date
    integer    -
  permission.tenant.lastUpdateTime.day
    integer    -
  permission.tenant.lastUpdateTime.hours
    integer    -
  permission.tenant.lastUpdateTime.minutes
    integer    -
  permission.tenant.lastUpdateTime.month
    integer    -
  permission.tenant.lastUpdateTime.nanos
    integer    -
  permission.tenant.lastUpdateTime.seconds
    integer    -
  permission.tenant.lastUpdateTime.time
    integer    -
  permission.tenant.lastUpdateTime.timezoneOffset
    integer    -
  permission.tenant.lastUpdateTime.year
    integer    -
  permission.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  permission.tenant.name
    string    名称
  permission.tenant.rdmDeleteFlag
    integer    是否删除标识
  permission.tenant.rdmExtensionType
    string    扩展类型
  permission.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  permission.tenant.securityLevel
    string    安全密级
  policy.className
    string    类名
  policy.controlledObjectId
    integer    受控对象id
  policy.controlledObjectName
    string    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  policy.controlledObjectType
    string    受控对象类型
  policy.createTime.date
    integer    -
  policy.createTime.day
    integer    -
  policy.createTime.hours
    integer    -
  policy.createTime.minutes
    integer    -
  policy.createTime.month
    integer    -
  policy.createTime.nanos
    integer    -
  policy.createTime.seconds
    integer    -
  policy.createTime.time
    integer    -
  policy.createTime.timezoneOffset
    integer    -
  policy.createTime.year
    integer    -
  policy.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  policy.dataEntityId
    integer    数据实体id
  policy.id
    integer    ID
  policy.lastUpdateTime.date
    integer    -
  policy.lastUpdateTime.day
    integer    -
  policy.lastUpdateTime.hours
    integer    -
  policy.lastUpdateTime.minutes
    integer    -
  policy.lastUpdateTime.month
    integer    -
  policy.lastUpdateTime.nanos
    integer    -
  policy.lastUpdateTime.seconds
    integer    -
  policy.lastUpdateTime.time
    integer    -
  policy.lastUpdateTime.timezoneOffset
    integer    -
  policy.lastUpdateTime.year
    integer    -
  policy.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  policy.negtive
    boolean    是否黑名单
  policy.policySet.className
    string    类名
  policy.policySet.code
    string    编码
  policy.policySet.createTime.date
    integer    -
  policy.policySet.createTime.day
    integer    -
  policy.policySet.createTime.hours
    integer    -
  policy.policySet.createTime.minutes
    integer    -
  policy.policySet.createTime.month
    integer    -
  policy.policySet.createTime.nanos
    integer    -
  policy.policySet.createTime.seconds
    integer    -
  policy.policySet.createTime.time
    integer    -
  policy.policySet.createTime.timezoneOffset
    integer    -
  policy.policySet.createTime.year
    integer    -
  policy.policySet.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  policy.policySet.description
    string    中文描述
  policy.policySet.descriptionEn
    string    英文描述
  policy.policySet.fullPath
    string    用于存储当前节点全路径
  policy.policySet.id
    integer    ID
  policy.policySet.lastUpdateTime.date
    integer    -
  policy.policySet.lastUpdateTime.day
    integer    -
  policy.policySet.lastUpdateTime.hours
    integer    -
  policy.policySet.lastUpdateTime.minutes
    integer    -
  policy.policySet.lastUpdateTime.month
    integer    -
  policy.policySet.lastUpdateTime.nanos
    integer    -
  policy.policySet.lastUpdateTime.seconds
    integer    -
  policy.policySet.lastUpdateTime.time
    integer    -
  policy.policySet.lastUpdateTime.timezoneOffset
    integer    -
  policy.policySet.lastUpdateTime.year
    integer    -
  policy.policySet.leafFlag
    boolean    是否叶子节点
  policy.policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  policy.policySet.name
    string    中文名称
  policy.policySet.nameEn
    string    英文名称
  policy.policySet.parentNode.clazz
    string    类名称
  policy.policySet.parentNode.id
    integer    ID
  policy.policySet.rawFullPath
    string    用于存储当前节点原始全路径
  policy.policySet.rdmDeleteFlag
    integer    是否删除标识
  policy.policySet.rdmExtensionType
    string    扩展类型
  policy.policySet.rdmVersion
    integer    系统版本，用于存储MONGO
  policy.policySet.rootNode.clazz
    string    类名称
  policy.policySet.rootNode.id
    integer    ID
  policy.policySet.tenant.className
    string    类名
  policy.policySet.tenant.code
    string    租户编码
  policy.policySet.tenant.createTime.date
    integer    -
  policy.policySet.tenant.createTime.day
    integer    -
  policy.policySet.tenant.createTime.hours
    integer    -
  policy.policySet.tenant.createTime.minutes
    integer    -
  policy.policySet.tenant.createTime.month
    integer    -
  policy.policySet.tenant.createTime.nanos
    integer    -
  policy.policySet.tenant.createTime.seconds
    integer    -
  policy.policySet.tenant.createTime.time
    integer    -
  policy.policySet.tenant.createTime.timezoneOffset
    integer    -
  policy.policySet.tenant.createTime.year
    integer    -
  policy.policySet.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  policy.policySet.tenant.dataSource
    string    租户使用的数据源名称
  policy.policySet.tenant.description
    string    描述
  policy.policySet.tenant.disableFlag
    boolean    失效标识
  policy.policySet.tenant.id
    integer    ID
  policy.policySet.tenant.kiaguid
    string    KIA密级
  policy.policySet.tenant.lastUpdateTime.date
    integer    -
  policy.policySet.tenant.lastUpdateTime.day
    integer    -
  policy.policySet.tenant.lastUpdateTime.hours
    integer    -
  policy.policySet.tenant.lastUpdateTime.minutes
    integer    -
  policy.policySet.tenant.lastUpdateTime.month
    integer    -
  policy.policySet.tenant.lastUpdateTime.nanos
    integer    -
  policy.policySet.tenant.lastUpdateTime.seconds
    integer    -
  policy.policySet.tenant.lastUpdateTime.time
    integer    -
  policy.policySet.tenant.lastUpdateTime.timezoneOffset
    integer    -
  policy.policySet.tenant.lastUpdateTime.year
    integer    -
  policy.policySet.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  policy.policySet.tenant.name
    string    名称
  policy.policySet.tenant.rdmDeleteFlag
    integer    是否删除标识
  policy.policySet.tenant.rdmExtensionType
    string    扩展类型
  policy.policySet.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  policy.policySet.tenant.securityLevel
    string    安全密级
  policy.principal.clazz
    string    类名称
  policy.principal.id
    integer    ID
  policy.rdmDeleteFlag
    integer    是否删除标识
  policy.rdmExtensionType
    string    扩展类型
  policy.rdmVersion
    integer    系统版本，用于存储MONGO
  policy.tenant.className
    string    类名
  policy.tenant.code
    string    租户编码
  policy.tenant.createTime.date
    integer    -
  policy.tenant.createTime.day
    integer    -
  policy.tenant.createTime.hours
    integer    -
  policy.tenant.createTime.minutes
    integer    -
  policy.tenant.createTime.month
    integer    -
  policy.tenant.createTime.nanos
    integer    -
  policy.tenant.createTime.seconds
    integer    -
  policy.tenant.createTime.time
    integer    -
  policy.tenant.createTime.timezoneOffset
    integer    -
  policy.tenant.createTime.year
    integer    -
  policy.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  policy.tenant.dataSource
    string    租户使用的数据源名称
  policy.tenant.description
    string    描述
  policy.tenant.disableFlag
    boolean    失效标识
  policy.tenant.id
    integer    ID
  policy.tenant.kiaguid
    string    KIA密级
  policy.tenant.lastUpdateTime.date
    integer    -
  policy.tenant.lastUpdateTime.day
    integer    -
  policy.tenant.lastUpdateTime.hours
    integer    -
  policy.tenant.lastUpdateTime.minutes
    integer    -
  policy.tenant.lastUpdateTime.month
    integer    -
  policy.tenant.lastUpdateTime.nanos
    integer    -
  policy.tenant.lastUpdateTime.seconds
    integer    -
  policy.tenant.lastUpdateTime.time
    integer    -
  policy.tenant.lastUpdateTime.timezoneOffset
    integer    -
  policy.tenant.lastUpdateTime.year
    integer    -
  policy.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  policy.tenant.name
    string    名称
  policy.tenant.rdmDeleteFlag
    integer    是否删除标识
  policy.tenant.rdmExtensionType
    string    扩展类型
  policy.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  policy.tenant.securityLevel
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
  "permission": {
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
  },
  "policy": {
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
