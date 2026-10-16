# CreateExaDefinitionLink

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/EXADefinitionLink/create`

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
  --params.columnName
    optional    string    body    列名称
  --params.constraint
    optional    string    body    属性约束集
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
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.sort
    optional    integer    body    排序
  --params.source.clazz
    optional    string    body    类名称
  --params.source.id
    optional    integer    body    ID
  --params.target.clazz
    optional    string    body    类名称
  --params.target.id
    optional    integer    body    ID
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT CreateExaDefinitionLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateExaDefinitionLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "columnName": "value",
      "constraint": "value",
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
      "rdmExtensionType": "value",
      "sort": 1,
      "source": {
        "clazz": "value",
        "id": 1
      },
      "target": {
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
hcloud IDT CreateExaDefinitionLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  className
    string    类名
  columnName
    string    列名称
  constraint
    string    属性约束集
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
    string    实体描述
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
  name
    string    实体姓名
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  sort
    integer    排序
  source.businessCode
    string    编码
  source.category
    string    属性分类
  source.className
    string    类名
  source.compose
    boolean    是否组合关系
  source.constraint
    string    属性约束集
  source.createTime.date
    integer    -
  source.createTime.day
    integer    -
  source.createTime.hours
    integer    -
  source.createTime.minutes
    integer    -
  source.createTime.month
    integer    -
  source.createTime.nanos
    integer    -
  source.createTime.seconds
    integer    -
  source.createTime.time
    integer    -
  source.createTime.timezoneOffset
    integer    -
  source.createTime.year
    integer    -
  source.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.description
    string    描述
  source.descriptionEn
    string    英文描述
  source.disableFlag
    boolean    失效标识
  source.enumDefaultValueNameEn
    string    枚举默认值的英文名称
  source.enumNameEn
    string    枚举类型的英文名称
  source.extendedInformation
    string    扩展信息
  source.id
    integer    ID
  source.kiaguid
    string    KIA密级
  source.lastUpdateTime.date
    integer    -
  source.lastUpdateTime.day
    integer    -
  source.lastUpdateTime.hours
    integer    -
  source.lastUpdateTime.minutes
    integer    -
  source.lastUpdateTime.month
    integer    -
  source.lastUpdateTime.nanos
    integer    -
  source.lastUpdateTime.seconds
    integer    -
  source.lastUpdateTime.time
    integer    -
  source.lastUpdateTime.timezoneOffset
    integer    -
  source.lastUpdateTime.year
    integer    -
  source.measuringUnit.basicUnit
    boolean    基本单位
  source.measuringUnit.businessCode
    string    业务编码
  source.measuringUnit.className
    string    类名
  source.measuringUnit.conversionRate
    string    换算率
  source.measuringUnit.createTime.date
    integer    -
  source.measuringUnit.createTime.day
    integer    -
  source.measuringUnit.createTime.hours
    integer    -
  source.measuringUnit.createTime.minutes
    integer    -
  source.measuringUnit.createTime.month
    integer    -
  source.measuringUnit.createTime.nanos
    integer    -
  source.measuringUnit.createTime.seconds
    integer    -
  source.measuringUnit.createTime.time
    integer    -
  source.measuringUnit.createTime.timezoneOffset
    integer    -
  source.measuringUnit.createTime.year
    integer    -
  source.measuringUnit.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.descriptionCn
    string    中文描述
  source.measuringUnit.descriptionEn
    string    英文描述
  source.measuringUnit.disableFlag
    boolean    失效标识
  source.measuringUnit.disabledTime.date
    integer    -
  source.measuringUnit.disabledTime.day
    integer    -
  source.measuringUnit.disabledTime.hours
    integer    -
  source.measuringUnit.disabledTime.minutes
    integer    -
  source.measuringUnit.disabledTime.month
    integer    -
  source.measuringUnit.disabledTime.nanos
    integer    -
  source.measuringUnit.disabledTime.seconds
    integer    -
  source.measuringUnit.disabledTime.time
    integer    -
  source.measuringUnit.disabledTime.timezoneOffset
    integer    -
  source.measuringUnit.disabledTime.year
    integer    -
  source.measuringUnit.enabledTime.date
    integer    -
  source.measuringUnit.enabledTime.day
    integer    -
  source.measuringUnit.enabledTime.hours
    integer    -
  source.measuringUnit.enabledTime.minutes
    integer    -
  source.measuringUnit.enabledTime.month
    integer    -
  source.measuringUnit.enabledTime.nanos
    integer    -
  source.measuringUnit.enabledTime.seconds
    integer    -
  source.measuringUnit.enabledTime.time
    integer    -
  source.measuringUnit.enabledTime.timezoneOffset
    integer    -
  source.measuringUnit.enabledTime.year
    integer    -
  source.measuringUnit.expirationTime.date
    integer    -
  source.measuringUnit.expirationTime.day
    integer    -
  source.measuringUnit.expirationTime.hours
    integer    -
  source.measuringUnit.expirationTime.minutes
    integer    -
  source.measuringUnit.expirationTime.month
    integer    -
  source.measuringUnit.expirationTime.nanos
    integer    -
  source.measuringUnit.expirationTime.seconds
    integer    -
  source.measuringUnit.expirationTime.time
    integer    -
  source.measuringUnit.expirationTime.timezoneOffset
    integer    -
  source.measuringUnit.expirationTime.year
    integer    -
  source.measuringUnit.extAttrMap
    object    -
  source.measuringUnit.extAttrs.[N].className
    string    类名
  source.measuringUnit.extAttrs.[N].createTime.date
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.day
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.hours
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.minutes
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.month
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.nanos
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.seconds
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.time
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.timezoneOffset
    integer    -
  source.measuringUnit.extAttrs.[N].createTime.year
    integer    -
  source.measuringUnit.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.extAttrs.[N].id
    integer    ID
  source.measuringUnit.extAttrs.[N].lastUpdateTime.date
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.day
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.hours
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.month
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.time
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  source.measuringUnit.extAttrs.[N].lastUpdateTime.year
    integer    -
  source.measuringUnit.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.extAttrs.[N].name
    string    名称
  source.measuringUnit.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  source.measuringUnit.extAttrs.[N].rdmExtensionType
    string    扩展类型
  source.measuringUnit.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  source.measuringUnit.extAttrs.[N].tenant.className
    string    类名
  source.measuringUnit.extAttrs.[N].tenant.code
    string    租户编码
  source.measuringUnit.extAttrs.[N].tenant.createTime.date
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.day
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.hours
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.minutes
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.month
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.nanos
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.seconds
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.time
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.createTime.year
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  source.measuringUnit.extAttrs.[N].tenant.description
    string    描述
  source.measuringUnit.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  source.measuringUnit.extAttrs.[N].tenant.id
    integer    ID
  source.measuringUnit.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  source.measuringUnit.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.extAttrs.[N].tenant.name
    string    名称
  source.measuringUnit.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  source.measuringUnit.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  source.measuringUnit.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.measuringUnit.extAttrs.[N].tenant.securityLevel
    string    安全密级
  source.measuringUnit.extAttrs.[N].type
    string    类型
  source.measuringUnit.extAttrs.[N].value
    object    值
  source.measuringUnit.id
    integer    ID
  source.measuringUnit.lastUpdateTime.date
    integer    -
  source.measuringUnit.lastUpdateTime.day
    integer    -
  source.measuringUnit.lastUpdateTime.hours
    integer    -
  source.measuringUnit.lastUpdateTime.minutes
    integer    -
  source.measuringUnit.lastUpdateTime.month
    integer    -
  source.measuringUnit.lastUpdateTime.nanos
    integer    -
  source.measuringUnit.lastUpdateTime.seconds
    integer    -
  source.measuringUnit.lastUpdateTime.time
    integer    -
  source.measuringUnit.lastUpdateTime.timezoneOffset
    integer    -
  source.measuringUnit.lastUpdateTime.year
    integer    -
  source.measuringUnit.measuringUnitCode
    string    计量单位编码
  source.measuringUnit.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.name
    string    名称
  source.measuringUnit.nameEn
    string    英文名称
  source.measuringUnit.rdmDeleteFlag
    integer    是否删除标识
  source.measuringUnit.rdmExtensionType
    string    扩展类型
  source.measuringUnit.rdmVersion
    integer    系统版本，用于存储MONGO
  source.measuringUnit.tenant.className
    string    类名
  source.measuringUnit.tenant.code
    string    租户编码
  source.measuringUnit.tenant.createTime.date
    integer    -
  source.measuringUnit.tenant.createTime.day
    integer    -
  source.measuringUnit.tenant.createTime.hours
    integer    -
  source.measuringUnit.tenant.createTime.minutes
    integer    -
  source.measuringUnit.tenant.createTime.month
    integer    -
  source.measuringUnit.tenant.createTime.nanos
    integer    -
  source.measuringUnit.tenant.createTime.seconds
    integer    -
  source.measuringUnit.tenant.createTime.time
    integer    -
  source.measuringUnit.tenant.createTime.timezoneOffset
    integer    -
  source.measuringUnit.tenant.createTime.year
    integer    -
  source.measuringUnit.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.tenant.dataSource
    string    租户使用的数据源名称
  source.measuringUnit.tenant.description
    string    描述
  source.measuringUnit.tenant.disableFlag
    boolean    失效标识
  source.measuringUnit.tenant.id
    integer    ID
  source.measuringUnit.tenant.kiaguid
    string    KIA密级
  source.measuringUnit.tenant.lastUpdateTime.date
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.day
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.hours
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.minutes
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.month
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.nanos
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.seconds
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.time
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.measuringUnit.tenant.lastUpdateTime.year
    integer    -
  source.measuringUnit.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.measuringUnit.tenant.name
    string    名称
  source.measuringUnit.tenant.rdmDeleteFlag
    integer    是否删除标识
  source.measuringUnit.tenant.rdmExtensionType
    string    扩展类型
  source.measuringUnit.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.measuringUnit.tenant.securityLevel
    string    安全密级
  source.measuringUnit.unitSymbol
    string    单位符号
  source.measuringUnit.unitType.clazz
    string    类名称
  source.measuringUnit.unitType.id
    integer    ID
  source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.name
    string    名称
  source.nameEn
    string    英文名称
  source.rdmDeleteFlag
    integer    是否删除标识
  source.rdmExtensionType
    string    扩展类型
  source.rdmVersion
    integer    系统版本，用于存储MONGO
  source.referenceId
    integer    参考对象ID
  source.referenceNameEn
    string    参考对象英文名
  source.referenceType
    string    参考对象类型
  source.securityLevel
    string    安全密级
  source.tenant.className
    string    类名
  source.tenant.code
    string    租户编码
  source.tenant.createTime.date
    integer    -
  source.tenant.createTime.day
    integer    -
  source.tenant.createTime.hours
    integer    -
  source.tenant.createTime.minutes
    integer    -
  source.tenant.createTime.month
    integer    -
  source.tenant.createTime.nanos
    integer    -
  source.tenant.createTime.seconds
    integer    -
  source.tenant.createTime.time
    integer    -
  source.tenant.createTime.timezoneOffset
    integer    -
  source.tenant.createTime.year
    integer    -
  source.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.tenant.dataSource
    string    租户使用的数据源名称
  source.tenant.description
    string    描述
  source.tenant.disableFlag
    boolean    失效标识
  source.tenant.id
    integer    ID
  source.tenant.kiaguid
    string    KIA密级
  source.tenant.lastUpdateTime.date
    integer    -
  source.tenant.lastUpdateTime.day
    integer    -
  source.tenant.lastUpdateTime.hours
    integer    -
  source.tenant.lastUpdateTime.minutes
    integer    -
  source.tenant.lastUpdateTime.month
    integer    -
  source.tenant.lastUpdateTime.nanos
    integer    -
  source.tenant.lastUpdateTime.seconds
    integer    -
  source.tenant.lastUpdateTime.time
    integer    -
  source.tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.tenant.lastUpdateTime.year
    integer    -
  source.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.tenant.name
    string    名称
  source.tenant.rdmDeleteFlag
    integer    是否删除标识
  source.tenant.rdmExtensionType
    string    扩展类型
  source.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.tenant.securityLevel
    string    安全密级
  source.type
    string    属性类型
  source.unitType.businessCode
    string    业务编码
  source.unitType.className
    string    类名
  source.unitType.createTime.date
    integer    -
  source.unitType.createTime.day
    integer    -
  source.unitType.createTime.hours
    integer    -
  source.unitType.createTime.minutes
    integer    -
  source.unitType.createTime.month
    integer    -
  source.unitType.createTime.nanos
    integer    -
  source.unitType.createTime.seconds
    integer    -
  source.unitType.createTime.time
    integer    -
  source.unitType.createTime.timezoneOffset
    integer    -
  source.unitType.createTime.year
    integer    -
  source.unitType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.descriptionCn
    string    中文描述
  source.unitType.descriptionEn
    string    英文描述
  source.unitType.disableFlag
    boolean    失效标识
  source.unitType.disabledTime.date
    integer    -
  source.unitType.disabledTime.day
    integer    -
  source.unitType.disabledTime.hours
    integer    -
  source.unitType.disabledTime.minutes
    integer    -
  source.unitType.disabledTime.month
    integer    -
  source.unitType.disabledTime.nanos
    integer    -
  source.unitType.disabledTime.seconds
    integer    -
  source.unitType.disabledTime.time
    integer    -
  source.unitType.disabledTime.timezoneOffset
    integer    -
  source.unitType.disabledTime.year
    integer    -
  source.unitType.enabledTime.date
    integer    -
  source.unitType.enabledTime.day
    integer    -
  source.unitType.enabledTime.hours
    integer    -
  source.unitType.enabledTime.minutes
    integer    -
  source.unitType.enabledTime.month
    integer    -
  source.unitType.enabledTime.nanos
    integer    -
  source.unitType.enabledTime.seconds
    integer    -
  source.unitType.enabledTime.time
    integer    -
  source.unitType.enabledTime.timezoneOffset
    integer    -
  source.unitType.enabledTime.year
    integer    -
  source.unitType.expirationTime.date
    integer    -
  source.unitType.expirationTime.day
    integer    -
  source.unitType.expirationTime.hours
    integer    -
  source.unitType.expirationTime.minutes
    integer    -
  source.unitType.expirationTime.month
    integer    -
  source.unitType.expirationTime.nanos
    integer    -
  source.unitType.expirationTime.seconds
    integer    -
  source.unitType.expirationTime.time
    integer    -
  source.unitType.expirationTime.timezoneOffset
    integer    -
  source.unitType.expirationTime.year
    integer    -
  source.unitType.extAttrMap
    object    -
  source.unitType.extAttrs.[N].className
    string    类名
  source.unitType.extAttrs.[N].createTime.date
    integer    -
  source.unitType.extAttrs.[N].createTime.day
    integer    -
  source.unitType.extAttrs.[N].createTime.hours
    integer    -
  source.unitType.extAttrs.[N].createTime.minutes
    integer    -
  source.unitType.extAttrs.[N].createTime.month
    integer    -
  source.unitType.extAttrs.[N].createTime.nanos
    integer    -
  source.unitType.extAttrs.[N].createTime.seconds
    integer    -
  source.unitType.extAttrs.[N].createTime.time
    integer    -
  source.unitType.extAttrs.[N].createTime.timezoneOffset
    integer    -
  source.unitType.extAttrs.[N].createTime.year
    integer    -
  source.unitType.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.extAttrs.[N].id
    integer    ID
  source.unitType.extAttrs.[N].lastUpdateTime.date
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.day
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.hours
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.month
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.time
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.extAttrs.[N].lastUpdateTime.year
    integer    -
  source.unitType.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.extAttrs.[N].name
    string    名称
  source.unitType.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  source.unitType.extAttrs.[N].rdmExtensionType
    string    扩展类型
  source.unitType.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.extAttrs.[N].tenant.className
    string    类名
  source.unitType.extAttrs.[N].tenant.code
    string    租户编码
  source.unitType.extAttrs.[N].tenant.createTime.date
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.day
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.hours
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.minutes
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.month
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.nanos
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.seconds
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.time
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  source.unitType.extAttrs.[N].tenant.createTime.year
    integer    -
  source.unitType.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  source.unitType.extAttrs.[N].tenant.description
    string    描述
  source.unitType.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  source.unitType.extAttrs.[N].tenant.id
    integer    ID
  source.unitType.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  source.unitType.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.extAttrs.[N].tenant.name
    string    名称
  source.unitType.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  source.unitType.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  source.unitType.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.extAttrs.[N].tenant.securityLevel
    string    安全密级
  source.unitType.extAttrs.[N].type
    string    类型
  source.unitType.extAttrs.[N].value
    object    值
  source.unitType.id
    integer    ID
  source.unitType.lastUpdateTime.date
    integer    -
  source.unitType.lastUpdateTime.day
    integer    -
  source.unitType.lastUpdateTime.hours
    integer    -
  source.unitType.lastUpdateTime.minutes
    integer    -
  source.unitType.lastUpdateTime.month
    integer    -
  source.unitType.lastUpdateTime.nanos
    integer    -
  source.unitType.lastUpdateTime.seconds
    integer    -
  source.unitType.lastUpdateTime.time
    integer    -
  source.unitType.lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.lastUpdateTime.year
    integer    -
  source.unitType.measuringUnitList.[N].basicUnit
    boolean    基本单位
  source.unitType.measuringUnitList.[N].businessCode
    string    业务编码
  source.unitType.measuringUnitList.[N].className
    string    类名
  source.unitType.measuringUnitList.[N].conversionRate
    string    换算率
  source.unitType.measuringUnitList.[N].createTime.date
    integer    -
  source.unitType.measuringUnitList.[N].createTime.day
    integer    -
  source.unitType.measuringUnitList.[N].createTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].createTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].createTime.month
    integer    -
  source.unitType.measuringUnitList.[N].createTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].createTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].createTime.time
    integer    -
  source.unitType.measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].createTime.year
    integer    -
  source.unitType.measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].descriptionCn
    string    中文描述
  source.unitType.measuringUnitList.[N].descriptionEn
    string    英文描述
  source.unitType.measuringUnitList.[N].disableFlag
    boolean    失效标识
  source.unitType.measuringUnitList.[N].disabledTime.date
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.day
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.month
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.time
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].disabledTime.year
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.date
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.day
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.month
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.time
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].enabledTime.year
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.date
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.day
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.month
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.time
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].expirationTime.year
    integer    -
  source.unitType.measuringUnitList.[N].extAttrMap
    object    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].className
    string    类名
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].extAttrs.[N].name
    string    名称
  source.unitType.measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  source.unitType.measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  source.unitType.measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  source.unitType.measuringUnitList.[N].extAttrs.[N].type
    string    类型
  source.unitType.measuringUnitList.[N].extAttrs.[N].value
    object    值
  source.unitType.measuringUnitList.[N].id
    integer    ID
  source.unitType.measuringUnitList.[N].lastUpdateTime.date
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.day
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.month
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.time
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].lastUpdateTime.year
    integer    -
  source.unitType.measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  source.unitType.measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].name
    string    名称
  source.unitType.measuringUnitList.[N].nameEn
    string    英文名称
  source.unitType.measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  source.unitType.measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  source.unitType.measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.measuringUnitList.[N].tenant.className
    string    类名
  source.unitType.measuringUnitList.[N].tenant.code
    string    租户编码
  source.unitType.measuringUnitList.[N].tenant.createTime.date
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.day
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.month
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.time
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].tenant.createTime.year
    integer    -
  source.unitType.measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  source.unitType.measuringUnitList.[N].tenant.description
    string    描述
  source.unitType.measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  source.unitType.measuringUnitList.[N].tenant.id
    integer    ID
  source.unitType.measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  source.unitType.measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.measuringUnitList.[N].tenant.name
    string    名称
  source.unitType.measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  source.unitType.measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  source.unitType.measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  source.unitType.measuringUnitList.[N].unitSymbol
    string    单位符号
  source.unitType.measuringUnitList.[N].unitType.clazz
    string    类名称
  source.unitType.measuringUnitList.[N].unitType.id
    integer    ID
  source.unitType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.name
    string    名称
  source.unitType.nameEn
    string    英文名称
  source.unitType.rdmDeleteFlag
    integer    是否删除标识
  source.unitType.rdmExtensionType
    string    扩展类型
  source.unitType.rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.tenant.className
    string    类名
  source.unitType.tenant.code
    string    租户编码
  source.unitType.tenant.createTime.date
    integer    -
  source.unitType.tenant.createTime.day
    integer    -
  source.unitType.tenant.createTime.hours
    integer    -
  source.unitType.tenant.createTime.minutes
    integer    -
  source.unitType.tenant.createTime.month
    integer    -
  source.unitType.tenant.createTime.nanos
    integer    -
  source.unitType.tenant.createTime.seconds
    integer    -
  source.unitType.tenant.createTime.time
    integer    -
  source.unitType.tenant.createTime.timezoneOffset
    integer    -
  source.unitType.tenant.createTime.year
    integer    -
  source.unitType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.tenant.dataSource
    string    租户使用的数据源名称
  source.unitType.tenant.description
    string    描述
  source.unitType.tenant.disableFlag
    boolean    失效标识
  source.unitType.tenant.id
    integer    ID
  source.unitType.tenant.kiaguid
    string    KIA密级
  source.unitType.tenant.lastUpdateTime.date
    integer    -
  source.unitType.tenant.lastUpdateTime.day
    integer    -
  source.unitType.tenant.lastUpdateTime.hours
    integer    -
  source.unitType.tenant.lastUpdateTime.minutes
    integer    -
  source.unitType.tenant.lastUpdateTime.month
    integer    -
  source.unitType.tenant.lastUpdateTime.nanos
    integer    -
  source.unitType.tenant.lastUpdateTime.seconds
    integer    -
  source.unitType.tenant.lastUpdateTime.time
    integer    -
  source.unitType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.unitType.tenant.lastUpdateTime.year
    integer    -
  source.unitType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.unitType.tenant.name
    string    名称
  source.unitType.tenant.rdmDeleteFlag
    integer    是否删除标识
  source.unitType.tenant.rdmExtensionType
    string    扩展类型
  source.unitType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.unitType.tenant.securityLevel
    string    安全密级
  source.unitType.unitGbFlag
    boolean    是否国标单位
  source.unitType.unitTypeCode
    string    单位分类编码
  target.className
    string    类名
  target.createTime.date
    integer    -
  target.createTime.day
    integer    -
  target.createTime.hours
    integer    -
  target.createTime.minutes
    integer    -
  target.createTime.month
    integer    -
  target.createTime.nanos
    integer    -
  target.createTime.seconds
    integer    -
  target.createTime.time
    integer    -
  target.createTime.timezoneOffset
    integer    -
  target.createTime.year
    integer    -
  target.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  target.id
    integer    ID
  target.lastUpdateTime.date
    integer    -
  target.lastUpdateTime.day
    integer    -
  target.lastUpdateTime.hours
    integer    -
  target.lastUpdateTime.minutes
    integer    -
  target.lastUpdateTime.month
    integer    -
  target.lastUpdateTime.nanos
    integer    -
  target.lastUpdateTime.seconds
    integer    -
  target.lastUpdateTime.time
    integer    -
  target.lastUpdateTime.timezoneOffset
    integer    -
  target.lastUpdateTime.year
    integer    -
  target.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  target.rdmDeleteFlag
    integer    是否删除标识
  target.rdmExtensionType
    string    扩展类型
  target.rdmVersion
    integer    系统版本，用于存储MONGO
  target.tenant.className
    string    类名
  target.tenant.code
    string    租户编码
  target.tenant.createTime.date
    integer    -
  target.tenant.createTime.day
    integer    -
  target.tenant.createTime.hours
    integer    -
  target.tenant.createTime.minutes
    integer    -
  target.tenant.createTime.month
    integer    -
  target.tenant.createTime.nanos
    integer    -
  target.tenant.createTime.seconds
    integer    -
  target.tenant.createTime.time
    integer    -
  target.tenant.createTime.timezoneOffset
    integer    -
  target.tenant.createTime.year
    integer    -
  target.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  target.tenant.dataSource
    string    租户使用的数据源名称
  target.tenant.description
    string    描述
  target.tenant.disableFlag
    boolean    失效标识
  target.tenant.id
    integer    ID
  target.tenant.kiaguid
    string    KIA密级
  target.tenant.lastUpdateTime.date
    integer    -
  target.tenant.lastUpdateTime.day
    integer    -
  target.tenant.lastUpdateTime.hours
    integer    -
  target.tenant.lastUpdateTime.minutes
    integer    -
  target.tenant.lastUpdateTime.month
    integer    -
  target.tenant.lastUpdateTime.nanos
    integer    -
  target.tenant.lastUpdateTime.seconds
    integer    -
  target.tenant.lastUpdateTime.time
    integer    -
  target.tenant.lastUpdateTime.timezoneOffset
    integer    -
  target.tenant.lastUpdateTime.year
    integer    -
  target.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  target.tenant.name
    string    名称
  target.tenant.rdmDeleteFlag
    integer    是否删除标识
  target.tenant.rdmExtensionType
    string    扩展类型
  target.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  target.tenant.securityLevel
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "className": "string",
  "columnName": "string",
  "constraint": "string",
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
  "sort": 0,
  "source": {
    "businessCode": "string",
    "category": "string",
    "className": "string",
    "compose": true,
    "constraint": "string",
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
    "enumDefaultValueNameEn": "string",
    "enumNameEn": "string",
    "extendedInformation": "string",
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
    "measuringUnit": {
      "basicUnit": true,
      "businessCode": "string",
      "className": "string",
      "conversionRate": "string",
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
      "descriptionCn": "string",
      "descriptionEn": "string",
      "disableFlag": false,
      "disabledTime": {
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
      "enabledTime": {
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
      "expirationTime": {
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
      "extAttrMap": {},
      "extAttrs": [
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
          "name": "string",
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
          "type": "string",
          "value": {}
        }
      ],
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
      "measuringUnitCode": "string",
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
      "unitSymbol": "string",
      "unitType": {
        "clazz": "string",
        "id": 0
      }
    },
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "referenceId": 0,
    "referenceNameEn": "string",
    "referenceType": "string",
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
    "type": "string",
    "unitType": {
      "businessCode": "string",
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
      "descriptionCn": "string",
      "descriptionEn": "string",
      "disableFlag": false,
      "disabledTime": {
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
      "enabledTime": {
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
      "expirationTime": {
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
      "extAttrMap": {},
      "extAttrs": [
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
          "name": "string",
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
          "type": "string",
          "value": {}
        }
      ],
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
      "measuringUnitList": [
        {
          "basicUnit": true,
          "businessCode": "string",
          "className": "string",
          "conversionRate": "string",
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
          "descriptionCn": "string",
          "descriptionEn": "string",
          "disableFlag": false,
          "disabledTime": {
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
          "enabledTime": {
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
          "expirationTime": {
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
          "extAttrMap": {},
          "extAttrs": [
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
              "name": "string",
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
              "type": "string",
              "value": {}
            }
          ],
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
          "measuringUnitCode": "string",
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
          "unitSymbol": "string",
          "unitType": {
            "clazz": "string",
            "id": 0
          }
        }
      ],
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
      "unitGbFlag": true,
      "unitTypeCode": "string"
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
