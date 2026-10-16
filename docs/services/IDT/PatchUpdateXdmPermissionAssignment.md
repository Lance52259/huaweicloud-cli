# PatchUpdateXdmPermissionAssignment

batchUpdate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPermissionAssignment/batchUpdate`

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
  --params.[N].permission.clazz
    optional    string    body    类名称
  --params.[N].permission.id
    optional    integer    body    ID
  --params.[N].policy.clazz
    optional    string    body    类名称
  --params.[N].policy.id
    optional    integer    body    ID
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. 执行 `hcloud IDT PatchUpdateXdmPermissionAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchUpdateXdmPermissionAssignment --skeleton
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
        "permission": {
          "clazz": "value",
          "id": 1
        },
        "policy": {
          "clazz": "value",
          "id": 1
        },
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
hcloud IDT PatchUpdateXdmPermissionAssignment --cli-profile=profileName --cli-jsonInput=request.json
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
  [N].permission.className
    string    类名
  [N].permission.controlledObjectId
    integer    控制对象的id
  [N].permission.controlledObjectName
    string    控制对象的名称
  [N].permission.controlledObjectType
    string    控制类型
  [N].permission.createTime.date
    integer    -
  [N].permission.createTime.day
    integer    -
  [N].permission.createTime.hours
    integer    -
  [N].permission.createTime.minutes
    integer    -
  [N].permission.createTime.month
    integer    -
  [N].permission.createTime.nanos
    integer    -
  [N].permission.createTime.seconds
    integer    -
  [N].permission.createTime.time
    integer    -
  [N].permission.createTime.timezoneOffset
    integer    -
  [N].permission.createTime.year
    integer    -
  [N].permission.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.dataEntityId
    integer    数据实体id
  [N].permission.id
    integer    ID
  [N].permission.lastUpdateTime.date
    integer    -
  [N].permission.lastUpdateTime.day
    integer    -
  [N].permission.lastUpdateTime.hours
    integer    -
  [N].permission.lastUpdateTime.minutes
    integer    -
  [N].permission.lastUpdateTime.month
    integer    -
  [N].permission.lastUpdateTime.nanos
    integer    -
  [N].permission.lastUpdateTime.seconds
    integer    -
  [N].permission.lastUpdateTime.time
    integer    -
  [N].permission.lastUpdateTime.timezoneOffset
    integer    -
  [N].permission.lastUpdateTime.year
    integer    -
  [N].permission.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.operation.className
    string    类名
  [N].permission.operation.code
    string    流水码
  [N].permission.operation.createTime.date
    integer    -
  [N].permission.operation.createTime.day
    integer    -
  [N].permission.operation.createTime.hours
    integer    -
  [N].permission.operation.createTime.minutes
    integer    -
  [N].permission.operation.createTime.month
    integer    -
  [N].permission.operation.createTime.nanos
    integer    -
  [N].permission.operation.createTime.seconds
    integer    -
  [N].permission.operation.createTime.time
    integer    -
  [N].permission.operation.createTime.timezoneOffset
    integer    -
  [N].permission.operation.createTime.year
    integer    -
  [N].permission.operation.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.operation.description
    string    描述
  [N].permission.operation.id
    integer    ID
  [N].permission.operation.lastUpdateTime.date
    integer    -
  [N].permission.operation.lastUpdateTime.day
    integer    -
  [N].permission.operation.lastUpdateTime.hours
    integer    -
  [N].permission.operation.lastUpdateTime.minutes
    integer    -
  [N].permission.operation.lastUpdateTime.month
    integer    -
  [N].permission.operation.lastUpdateTime.nanos
    integer    -
  [N].permission.operation.lastUpdateTime.seconds
    integer    -
  [N].permission.operation.lastUpdateTime.time
    integer    -
  [N].permission.operation.lastUpdateTime.timezoneOffset
    integer    -
  [N].permission.operation.lastUpdateTime.year
    integer    -
  [N].permission.operation.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.operation.name
    string    中文名称
  [N].permission.operation.nameEn
    string    英文名称
  [N].permission.operation.rdmDeleteFlag
    integer    是否删除标识
  [N].permission.operation.rdmExtensionType
    string    扩展类型
  [N].permission.operation.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].permission.operation.tenant.className
    string    类名
  [N].permission.operation.tenant.code
    string    租户编码
  [N].permission.operation.tenant.createTime.date
    integer    -
  [N].permission.operation.tenant.createTime.day
    integer    -
  [N].permission.operation.tenant.createTime.hours
    integer    -
  [N].permission.operation.tenant.createTime.minutes
    integer    -
  [N].permission.operation.tenant.createTime.month
    integer    -
  [N].permission.operation.tenant.createTime.nanos
    integer    -
  [N].permission.operation.tenant.createTime.seconds
    integer    -
  [N].permission.operation.tenant.createTime.time
    integer    -
  [N].permission.operation.tenant.createTime.timezoneOffset
    integer    -
  [N].permission.operation.tenant.createTime.year
    integer    -
  [N].permission.operation.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.operation.tenant.dataSource
    string    租户使用的数据源名称
  [N].permission.operation.tenant.description
    string    描述
  [N].permission.operation.tenant.disableFlag
    boolean    失效标识
  [N].permission.operation.tenant.id
    integer    ID
  [N].permission.operation.tenant.kiaguid
    string    KIA密级
  [N].permission.operation.tenant.lastUpdateTime.date
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.day
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.hours
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.minutes
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.month
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.nanos
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.seconds
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.time
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].permission.operation.tenant.lastUpdateTime.year
    integer    -
  [N].permission.operation.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.operation.tenant.name
    string    名称
  [N].permission.operation.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].permission.operation.tenant.rdmExtensionType
    string    扩展类型
  [N].permission.operation.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].permission.operation.tenant.securityLevel
    string    安全密级
  [N].permission.rdmDeleteFlag
    integer    是否删除标识
  [N].permission.rdmExtensionType
    string    扩展类型
  [N].permission.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].permission.tenant.className
    string    类名
  [N].permission.tenant.code
    string    租户编码
  [N].permission.tenant.createTime.date
    integer    -
  [N].permission.tenant.createTime.day
    integer    -
  [N].permission.tenant.createTime.hours
    integer    -
  [N].permission.tenant.createTime.minutes
    integer    -
  [N].permission.tenant.createTime.month
    integer    -
  [N].permission.tenant.createTime.nanos
    integer    -
  [N].permission.tenant.createTime.seconds
    integer    -
  [N].permission.tenant.createTime.time
    integer    -
  [N].permission.tenant.createTime.timezoneOffset
    integer    -
  [N].permission.tenant.createTime.year
    integer    -
  [N].permission.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.tenant.dataSource
    string    租户使用的数据源名称
  [N].permission.tenant.description
    string    描述
  [N].permission.tenant.disableFlag
    boolean    失效标识
  [N].permission.tenant.id
    integer    ID
  [N].permission.tenant.kiaguid
    string    KIA密级
  [N].permission.tenant.lastUpdateTime.date
    integer    -
  [N].permission.tenant.lastUpdateTime.day
    integer    -
  [N].permission.tenant.lastUpdateTime.hours
    integer    -
  [N].permission.tenant.lastUpdateTime.minutes
    integer    -
  [N].permission.tenant.lastUpdateTime.month
    integer    -
  [N].permission.tenant.lastUpdateTime.nanos
    integer    -
  [N].permission.tenant.lastUpdateTime.seconds
    integer    -
  [N].permission.tenant.lastUpdateTime.time
    integer    -
  [N].permission.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].permission.tenant.lastUpdateTime.year
    integer    -
  [N].permission.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].permission.tenant.name
    string    名称
  [N].permission.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].permission.tenant.rdmExtensionType
    string    扩展类型
  [N].permission.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].permission.tenant.securityLevel
    string    安全密级
  [N].policy.className
    string    类名
  [N].policy.controlledObjectId
    integer    受控对象id
  [N].policy.controlledObjectName
    string    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  [N].policy.controlledObjectType
    string    受控对象类型
  [N].policy.createTime.date
    integer    -
  [N].policy.createTime.day
    integer    -
  [N].policy.createTime.hours
    integer    -
  [N].policy.createTime.minutes
    integer    -
  [N].policy.createTime.month
    integer    -
  [N].policy.createTime.nanos
    integer    -
  [N].policy.createTime.seconds
    integer    -
  [N].policy.createTime.time
    integer    -
  [N].policy.createTime.timezoneOffset
    integer    -
  [N].policy.createTime.year
    integer    -
  [N].policy.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.dataEntityId
    integer    数据实体id
  [N].policy.id
    integer    ID
  [N].policy.lastUpdateTime.date
    integer    -
  [N].policy.lastUpdateTime.day
    integer    -
  [N].policy.lastUpdateTime.hours
    integer    -
  [N].policy.lastUpdateTime.minutes
    integer    -
  [N].policy.lastUpdateTime.month
    integer    -
  [N].policy.lastUpdateTime.nanos
    integer    -
  [N].policy.lastUpdateTime.seconds
    integer    -
  [N].policy.lastUpdateTime.time
    integer    -
  [N].policy.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.lastUpdateTime.year
    integer    -
  [N].policy.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.negtive
    boolean    是否黑名单
  [N].policy.policySet.className
    string    类名
  [N].policy.policySet.code
    string    编码
  [N].policy.policySet.createTime.date
    integer    -
  [N].policy.policySet.createTime.day
    integer    -
  [N].policy.policySet.createTime.hours
    integer    -
  [N].policy.policySet.createTime.minutes
    integer    -
  [N].policy.policySet.createTime.month
    integer    -
  [N].policy.policySet.createTime.nanos
    integer    -
  [N].policy.policySet.createTime.seconds
    integer    -
  [N].policy.policySet.createTime.time
    integer    -
  [N].policy.policySet.createTime.timezoneOffset
    integer    -
  [N].policy.policySet.createTime.year
    integer    -
  [N].policy.policySet.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.description
    string    中文描述
  [N].policy.policySet.descriptionEn
    string    英文描述
  [N].policy.policySet.fullPath
    string    用于存储当前节点全路径
  [N].policy.policySet.id
    integer    ID
  [N].policy.policySet.lastUpdateTime.date
    integer    -
  [N].policy.policySet.lastUpdateTime.day
    integer    -
  [N].policy.policySet.lastUpdateTime.hours
    integer    -
  [N].policy.policySet.lastUpdateTime.minutes
    integer    -
  [N].policy.policySet.lastUpdateTime.month
    integer    -
  [N].policy.policySet.lastUpdateTime.nanos
    integer    -
  [N].policy.policySet.lastUpdateTime.seconds
    integer    -
  [N].policy.policySet.lastUpdateTime.time
    integer    -
  [N].policy.policySet.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.policySet.lastUpdateTime.year
    integer    -
  [N].policy.policySet.leafFlag
    boolean    是否叶子节点
  [N].policy.policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.name
    string    中文名称
  [N].policy.policySet.nameEn
    string    英文名称
  [N].policy.policySet.parentNode.clazz
    string    类名称
  [N].policy.policySet.parentNode.id
    integer    ID
  [N].policy.policySet.rawFullPath
    string    用于存储当前节点原始全路径
  [N].policy.policySet.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.policySet.rdmExtensionType
    string    扩展类型
  [N].policy.policySet.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.policySet.rootNode.clazz
    string    类名称
  [N].policy.policySet.rootNode.id
    integer    ID
  [N].policy.policySet.tenant.className
    string    类名
  [N].policy.policySet.tenant.code
    string    租户编码
  [N].policy.policySet.tenant.createTime.date
    integer    -
  [N].policy.policySet.tenant.createTime.day
    integer    -
  [N].policy.policySet.tenant.createTime.hours
    integer    -
  [N].policy.policySet.tenant.createTime.minutes
    integer    -
  [N].policy.policySet.tenant.createTime.month
    integer    -
  [N].policy.policySet.tenant.createTime.nanos
    integer    -
  [N].policy.policySet.tenant.createTime.seconds
    integer    -
  [N].policy.policySet.tenant.createTime.time
    integer    -
  [N].policy.policySet.tenant.createTime.timezoneOffset
    integer    -
  [N].policy.policySet.tenant.createTime.year
    integer    -
  [N].policy.policySet.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.tenant.dataSource
    string    租户使用的数据源名称
  [N].policy.policySet.tenant.description
    string    描述
  [N].policy.policySet.tenant.disableFlag
    boolean    失效标识
  [N].policy.policySet.tenant.id
    integer    ID
  [N].policy.policySet.tenant.kiaguid
    string    KIA密级
  [N].policy.policySet.tenant.lastUpdateTime.date
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.day
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.hours
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.minutes
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.month
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.nanos
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.seconds
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.time
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.year
    integer    -
  [N].policy.policySet.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.tenant.name
    string    名称
  [N].policy.policySet.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.policySet.tenant.rdmExtensionType
    string    扩展类型
  [N].policy.policySet.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.policySet.tenant.securityLevel
    string    安全密级
  [N].policy.principal.clazz
    string    类名称
  [N].policy.principal.id
    integer    ID
  [N].policy.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.rdmExtensionType
    string    扩展类型
  [N].policy.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.tenant.className
    string    类名
  [N].policy.tenant.code
    string    租户编码
  [N].policy.tenant.createTime.date
    integer    -
  [N].policy.tenant.createTime.day
    integer    -
  [N].policy.tenant.createTime.hours
    integer    -
  [N].policy.tenant.createTime.minutes
    integer    -
  [N].policy.tenant.createTime.month
    integer    -
  [N].policy.tenant.createTime.nanos
    integer    -
  [N].policy.tenant.createTime.seconds
    integer    -
  [N].policy.tenant.createTime.time
    integer    -
  [N].policy.tenant.createTime.timezoneOffset
    integer    -
  [N].policy.tenant.createTime.year
    integer    -
  [N].policy.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.tenant.dataSource
    string    租户使用的数据源名称
  [N].policy.tenant.description
    string    描述
  [N].policy.tenant.disableFlag
    boolean    失效标识
  [N].policy.tenant.id
    integer    ID
  [N].policy.tenant.kiaguid
    string    KIA密级
  [N].policy.tenant.lastUpdateTime.date
    integer    -
  [N].policy.tenant.lastUpdateTime.day
    integer    -
  [N].policy.tenant.lastUpdateTime.hours
    integer    -
  [N].policy.tenant.lastUpdateTime.minutes
    integer    -
  [N].policy.tenant.lastUpdateTime.month
    integer    -
  [N].policy.tenant.lastUpdateTime.nanos
    integer    -
  [N].policy.tenant.lastUpdateTime.seconds
    integer    -
  [N].policy.tenant.lastUpdateTime.time
    integer    -
  [N].policy.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.tenant.lastUpdateTime.year
    integer    -
  [N].policy.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.tenant.name
    string    名称
  [N].policy.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.tenant.rdmExtensionType
    string    扩展类型
  [N].policy.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.tenant.securityLevel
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
