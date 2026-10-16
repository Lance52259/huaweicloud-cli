# ListHistoryDataExaDefinitionLink

queryHistoryData

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/EXADefinitionLink/queryHistoryData`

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

1. 执行 `hcloud IDT ListHistoryDataExaDefinitionLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListHistoryDataExaDefinitionLink --skeleton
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
hcloud IDT ListHistoryDataExaDefinitionLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名称
  [N].columnName
    string    列名称
  [N].constraint
    string    属性约束集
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
  [N].sort
    integer    排序
  [N].source.businessCode
    string    编码
  [N].source.category
    string    属性分类
  [N].source.className
    string    类名称
  [N].source.compose
    boolean    是否组合关系
  [N].source.constraint
    string    属性约束集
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.description
    string    描述
  [N].source.descriptionEn
    string    英文描述
  [N].source.disableFlag
    boolean    失效标识
  [N].source.enumDefaultValueNameEn
    string    枚举默认值的英文名称
  [N].source.enumNameEn
    string    枚举类型的英文名称
  [N].source.extendedInformation
    string    扩展信息
  [N].source.id
    integer    ID
  [N].source.kiaguid
    string    KIA密级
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
  [N].source.measuringUnit.basicUnit
    boolean    基本单位
  [N].source.measuringUnit.businessCode
    string    业务编码
  [N].source.measuringUnit.className
    string    类名称
  [N].source.measuringUnit.conversionRate
    string    换算率
  [N].source.measuringUnit.createTime.date
    integer    -
  [N].source.measuringUnit.createTime.day
    integer    -
  [N].source.measuringUnit.createTime.hours
    integer    -
  [N].source.measuringUnit.createTime.minutes
    integer    -
  [N].source.measuringUnit.createTime.month
    integer    -
  [N].source.measuringUnit.createTime.nanos
    integer    -
  [N].source.measuringUnit.createTime.seconds
    integer    -
  [N].source.measuringUnit.createTime.time
    integer    -
  [N].source.measuringUnit.createTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.createTime.year
    integer    -
  [N].source.measuringUnit.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.measuringUnit.descriptionCn
    string    中文描述
  [N].source.measuringUnit.descriptionEn
    string    英文描述
  [N].source.measuringUnit.disableFlag
    boolean    失效标识
  [N].source.measuringUnit.disabledTime.date
    integer    -
  [N].source.measuringUnit.disabledTime.day
    integer    -
  [N].source.measuringUnit.disabledTime.hours
    integer    -
  [N].source.measuringUnit.disabledTime.minutes
    integer    -
  [N].source.measuringUnit.disabledTime.month
    integer    -
  [N].source.measuringUnit.disabledTime.nanos
    integer    -
  [N].source.measuringUnit.disabledTime.seconds
    integer    -
  [N].source.measuringUnit.disabledTime.time
    integer    -
  [N].source.measuringUnit.disabledTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.disabledTime.year
    integer    -
  [N].source.measuringUnit.enabledTime.date
    integer    -
  [N].source.measuringUnit.enabledTime.day
    integer    -
  [N].source.measuringUnit.enabledTime.hours
    integer    -
  [N].source.measuringUnit.enabledTime.minutes
    integer    -
  [N].source.measuringUnit.enabledTime.month
    integer    -
  [N].source.measuringUnit.enabledTime.nanos
    integer    -
  [N].source.measuringUnit.enabledTime.seconds
    integer    -
  [N].source.measuringUnit.enabledTime.time
    integer    -
  [N].source.measuringUnit.enabledTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.enabledTime.year
    integer    -
  [N].source.measuringUnit.expirationTime.date
    integer    -
  [N].source.measuringUnit.expirationTime.day
    integer    -
  [N].source.measuringUnit.expirationTime.hours
    integer    -
  [N].source.measuringUnit.expirationTime.minutes
    integer    -
  [N].source.measuringUnit.expirationTime.month
    integer    -
  [N].source.measuringUnit.expirationTime.nanos
    integer    -
  [N].source.measuringUnit.expirationTime.seconds
    integer    -
  [N].source.measuringUnit.expirationTime.time
    integer    -
  [N].source.measuringUnit.expirationTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.expirationTime.year
    integer    -
  [N].source.measuringUnit.extAttrMap
    object    -
  [N].source.measuringUnit.extAttrs.[N].className
    string    类名
  [N].source.measuringUnit.extAttrs.[N].createTime.date
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.day
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.hours
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.minutes
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.month
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.nanos
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.seconds
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.time
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.extAttrs.[N].createTime.year
    integer    -
  [N].source.measuringUnit.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.measuringUnit.extAttrs.[N].id
    integer    ID
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].source.measuringUnit.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.measuringUnit.extAttrs.[N].name
    string    名称
  [N].source.measuringUnit.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].source.measuringUnit.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].source.measuringUnit.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.measuringUnit.extAttrs.[N].tenant.className
    string    类名
  [N].source.measuringUnit.extAttrs.[N].tenant.code
    string    租户编码
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.measuringUnit.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.measuringUnit.extAttrs.[N].tenant.description
    string    描述
  [N].source.measuringUnit.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.measuringUnit.extAttrs.[N].tenant.id
    integer    ID
  [N].source.measuringUnit.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.measuringUnit.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.measuringUnit.extAttrs.[N].tenant.name
    string    名称
  [N].source.measuringUnit.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.measuringUnit.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.measuringUnit.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.measuringUnit.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].source.measuringUnit.extAttrs.[N].type
    string    类型
  [N].source.measuringUnit.extAttrs.[N].value
    object    值
  [N].source.measuringUnit.id
    integer    ID
  [N].source.measuringUnit.lastUpdateTime.date
    integer    -
  [N].source.measuringUnit.lastUpdateTime.day
    integer    -
  [N].source.measuringUnit.lastUpdateTime.hours
    integer    -
  [N].source.measuringUnit.lastUpdateTime.minutes
    integer    -
  [N].source.measuringUnit.lastUpdateTime.month
    integer    -
  [N].source.measuringUnit.lastUpdateTime.nanos
    integer    -
  [N].source.measuringUnit.lastUpdateTime.seconds
    integer    -
  [N].source.measuringUnit.lastUpdateTime.time
    integer    -
  [N].source.measuringUnit.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.lastUpdateTime.year
    integer    -
  [N].source.measuringUnit.measuringUnitCode
    string    计量单位编码
  [N].source.measuringUnit.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.measuringUnit.name
    string    名称
  [N].source.measuringUnit.nameEn
    string    英文名称
  [N].source.measuringUnit.rdmDeleteFlag
    integer    删除标志
  [N].source.measuringUnit.rdmExtensionType
    string    扩展类型
  [N].source.measuringUnit.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.measuringUnit.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.measuringUnit.tenant.className
    string    类名称
  [N].source.measuringUnit.tenant.code
    string    租户编码
  [N].source.measuringUnit.tenant.createTime.date
    integer    -
  [N].source.measuringUnit.tenant.createTime.day
    integer    -
  [N].source.measuringUnit.tenant.createTime.hours
    integer    -
  [N].source.measuringUnit.tenant.createTime.minutes
    integer    -
  [N].source.measuringUnit.tenant.createTime.month
    integer    -
  [N].source.measuringUnit.tenant.createTime.nanos
    integer    -
  [N].source.measuringUnit.tenant.createTime.seconds
    integer    -
  [N].source.measuringUnit.tenant.createTime.time
    integer    -
  [N].source.measuringUnit.tenant.createTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.tenant.createTime.year
    integer    -
  [N].source.measuringUnit.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.measuringUnit.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.measuringUnit.tenant.description
    string    描述
  [N].source.measuringUnit.tenant.disableFlag
    boolean    失效标识
  [N].source.measuringUnit.tenant.id
    integer    ID
  [N].source.measuringUnit.tenant.kiaguid
    string    KIA密级
  [N].source.measuringUnit.tenant.lastUpdateTime.date
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.day
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.hours
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.month
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.time
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.measuringUnit.tenant.lastUpdateTime.year
    integer    -
  [N].source.measuringUnit.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.measuringUnit.tenant.name
    string    名称
  [N].source.measuringUnit.tenant.rdmDeleteFlag
    integer    删除标志
  [N].source.measuringUnit.tenant.rdmExtensionType
    string    扩展类型
  [N].source.measuringUnit.tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.measuringUnit.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.measuringUnit.tenant.securityLevel
    string    安全密级
  [N].source.measuringUnit.unitSymbol
    string    单位符号
  [N].source.measuringUnit.unitType.clazz
    string    类名称
  [N].source.measuringUnit.unitType.id
    integer    ID
  [N].source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.name
    string    名称
  [N].source.nameEn
    string    英文名称
  [N].source.rdmDeleteFlag
    integer    删除标志
  [N].source.rdmExtensionType
    string    扩展类型
  [N].source.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.referenceId
    integer    参考对象ID
  [N].source.referenceNameEn
    string    参考对象英文名
  [N].source.referenceType
    string    参考对象类型
  [N].source.securityLevel
    string    安全密级
  [N].source.tenant.className
    string    类名称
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.tenant.name
    string    名称
  [N].source.tenant.rdmDeleteFlag
    integer    删除标志
  [N].source.tenant.rdmExtensionType
    string    扩展类型
  [N].source.tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.tenant.securityLevel
    string    安全密级
  [N].source.type
    string    属性类型
  [N].source.unitType.businessCode
    string    业务编码
  [N].source.unitType.className
    string    类名称
  [N].source.unitType.createTime.date
    integer    -
  [N].source.unitType.createTime.day
    integer    -
  [N].source.unitType.createTime.hours
    integer    -
  [N].source.unitType.createTime.minutes
    integer    -
  [N].source.unitType.createTime.month
    integer    -
  [N].source.unitType.createTime.nanos
    integer    -
  [N].source.unitType.createTime.seconds
    integer    -
  [N].source.unitType.createTime.time
    integer    -
  [N].source.unitType.createTime.timezoneOffset
    integer    -
  [N].source.unitType.createTime.year
    integer    -
  [N].source.unitType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.descriptionCn
    string    中文描述
  [N].source.unitType.descriptionEn
    string    英文描述
  [N].source.unitType.disableFlag
    boolean    失效标识
  [N].source.unitType.disabledTime.date
    integer    -
  [N].source.unitType.disabledTime.day
    integer    -
  [N].source.unitType.disabledTime.hours
    integer    -
  [N].source.unitType.disabledTime.minutes
    integer    -
  [N].source.unitType.disabledTime.month
    integer    -
  [N].source.unitType.disabledTime.nanos
    integer    -
  [N].source.unitType.disabledTime.seconds
    integer    -
  [N].source.unitType.disabledTime.time
    integer    -
  [N].source.unitType.disabledTime.timezoneOffset
    integer    -
  [N].source.unitType.disabledTime.year
    integer    -
  [N].source.unitType.enabledTime.date
    integer    -
  [N].source.unitType.enabledTime.day
    integer    -
  [N].source.unitType.enabledTime.hours
    integer    -
  [N].source.unitType.enabledTime.minutes
    integer    -
  [N].source.unitType.enabledTime.month
    integer    -
  [N].source.unitType.enabledTime.nanos
    integer    -
  [N].source.unitType.enabledTime.seconds
    integer    -
  [N].source.unitType.enabledTime.time
    integer    -
  [N].source.unitType.enabledTime.timezoneOffset
    integer    -
  [N].source.unitType.enabledTime.year
    integer    -
  [N].source.unitType.expirationTime.date
    integer    -
  [N].source.unitType.expirationTime.day
    integer    -
  [N].source.unitType.expirationTime.hours
    integer    -
  [N].source.unitType.expirationTime.minutes
    integer    -
  [N].source.unitType.expirationTime.month
    integer    -
  [N].source.unitType.expirationTime.nanos
    integer    -
  [N].source.unitType.expirationTime.seconds
    integer    -
  [N].source.unitType.expirationTime.time
    integer    -
  [N].source.unitType.expirationTime.timezoneOffset
    integer    -
  [N].source.unitType.expirationTime.year
    integer    -
  [N].source.unitType.extAttrMap
    object    -
  [N].source.unitType.extAttrs.[N].className
    string    类名
  [N].source.unitType.extAttrs.[N].createTime.date
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.day
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.hours
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.minutes
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.month
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.nanos
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.seconds
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.time
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].source.unitType.extAttrs.[N].createTime.year
    integer    -
  [N].source.unitType.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.extAttrs.[N].id
    integer    ID
  [N].source.unitType.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].source.unitType.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.extAttrs.[N].name
    string    名称
  [N].source.unitType.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].source.unitType.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].source.unitType.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.extAttrs.[N].tenant.className
    string    类名
  [N].source.unitType.extAttrs.[N].tenant.code
    string    租户编码
  [N].source.unitType.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.unitType.extAttrs.[N].tenant.description
    string    描述
  [N].source.unitType.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.unitType.extAttrs.[N].tenant.id
    integer    ID
  [N].source.unitType.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.unitType.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.extAttrs.[N].tenant.name
    string    名称
  [N].source.unitType.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.unitType.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.unitType.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].source.unitType.extAttrs.[N].type
    string    类型
  [N].source.unitType.extAttrs.[N].value
    object    值
  [N].source.unitType.id
    integer    ID
  [N].source.unitType.lastUpdateTime.date
    integer    -
  [N].source.unitType.lastUpdateTime.day
    integer    -
  [N].source.unitType.lastUpdateTime.hours
    integer    -
  [N].source.unitType.lastUpdateTime.minutes
    integer    -
  [N].source.unitType.lastUpdateTime.month
    integer    -
  [N].source.unitType.lastUpdateTime.nanos
    integer    -
  [N].source.unitType.lastUpdateTime.seconds
    integer    -
  [N].source.unitType.lastUpdateTime.time
    integer    -
  [N].source.unitType.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.lastUpdateTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].basicUnit
    boolean    基本单位
  [N].source.unitType.measuringUnitList.[N].businessCode
    string    业务编码
  [N].source.unitType.measuringUnitList.[N].className
    string    类名称
  [N].source.unitType.measuringUnitList.[N].conversionRate
    string    换算率
  [N].source.unitType.measuringUnitList.[N].createTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].createTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.measuringUnitList.[N].descriptionCn
    string    中文描述
  [N].source.unitType.measuringUnitList.[N].descriptionEn
    string    英文描述
  [N].source.unitType.measuringUnitList.[N].disableFlag
    boolean    失效标识
  [N].source.unitType.measuringUnitList.[N].disabledTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].disabledTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].enabledTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].expirationTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrMap
    object    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].className
    string    类名
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].name
    string    名称
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].type
    string    类型
  [N].source.unitType.measuringUnitList.[N].extAttrs.[N].value
    object    值
  [N].source.unitType.measuringUnitList.[N].id
    integer    ID
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].lastUpdateTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  [N].source.unitType.measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.measuringUnitList.[N].name
    string    名称
  [N].source.unitType.measuringUnitList.[N].nameEn
    string    英文名称
  [N].source.unitType.measuringUnitList.[N].rdmDeleteFlag
    integer    删除标志
  [N].source.unitType.measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  [N].source.unitType.measuringUnitList.[N].rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.unitType.measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.measuringUnitList.[N].tenant.className
    string    类名称
  [N].source.unitType.measuringUnitList.[N].tenant.code
    string    租户编码
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.createTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].source.unitType.measuringUnitList.[N].tenant.description
    string    描述
  [N].source.unitType.measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  [N].source.unitType.measuringUnitList.[N].tenant.id
    integer    ID
  [N].source.unitType.measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].source.unitType.measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.measuringUnitList.[N].tenant.name
    string    名称
  [N].source.unitType.measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    删除标志
  [N].source.unitType.measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].source.unitType.measuringUnitList.[N].tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.unitType.measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  [N].source.unitType.measuringUnitList.[N].unitSymbol
    string    单位符号
  [N].source.unitType.measuringUnitList.[N].unitType.clazz
    string    类名称
  [N].source.unitType.measuringUnitList.[N].unitType.id
    integer    ID
  [N].source.unitType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.name
    string    名称
  [N].source.unitType.nameEn
    string    英文名称
  [N].source.unitType.rdmDeleteFlag
    integer    删除标志
  [N].source.unitType.rdmExtensionType
    string    扩展类型
  [N].source.unitType.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.unitType.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.tenant.className
    string    类名称
  [N].source.unitType.tenant.code
    string    租户编码
  [N].source.unitType.tenant.createTime.date
    integer    -
  [N].source.unitType.tenant.createTime.day
    integer    -
  [N].source.unitType.tenant.createTime.hours
    integer    -
  [N].source.unitType.tenant.createTime.minutes
    integer    -
  [N].source.unitType.tenant.createTime.month
    integer    -
  [N].source.unitType.tenant.createTime.nanos
    integer    -
  [N].source.unitType.tenant.createTime.seconds
    integer    -
  [N].source.unitType.tenant.createTime.time
    integer    -
  [N].source.unitType.tenant.createTime.timezoneOffset
    integer    -
  [N].source.unitType.tenant.createTime.year
    integer    -
  [N].source.unitType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.unitType.tenant.description
    string    描述
  [N].source.unitType.tenant.disableFlag
    boolean    失效标识
  [N].source.unitType.tenant.id
    integer    ID
  [N].source.unitType.tenant.kiaguid
    string    KIA密级
  [N].source.unitType.tenant.lastUpdateTime.date
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.day
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.hours
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.month
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.time
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.unitType.tenant.lastUpdateTime.year
    integer    -
  [N].source.unitType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].source.unitType.tenant.name
    string    名称
  [N].source.unitType.tenant.rdmDeleteFlag
    integer    删除标志
  [N].source.unitType.tenant.rdmExtensionType
    string    扩展类型
  [N].source.unitType.tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].source.unitType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.unitType.tenant.securityLevel
    string    安全密级
  [N].source.unitType.unitGbFlag
    boolean    是否国标单位
  [N].source.unitType.unitTypeCode
    string    单位分类编码
  [N].target.className
    string    类名称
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].target.rdmDeleteFlag
    integer    删除标志
  [N].target.rdmExtensionType
    string    扩展类型
  [N].target.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].target.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.className
    string    类名称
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
    string    创建人，格式为“工号+姓名”。例如：00000+张三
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
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].target.tenant.name
    string    名称
  [N].target.tenant.rdmDeleteFlag
    integer    删除标志
  [N].target.tenant.rdmExtensionType
    string    扩展类型
  [N].target.tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].target.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.securityLevel
    string    安全密级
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
      "rdmOperationType": "CASCADE",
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
        "rdmOperationType": "CASCADE",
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
