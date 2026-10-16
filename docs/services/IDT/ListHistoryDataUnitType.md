# ListHistoryDataUnitType

queryHistoryData

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/UnitType/queryHistoryData`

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

1. 执行 `hcloud IDT ListHistoryDataUnitType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListHistoryDataUnitType --skeleton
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
hcloud IDT ListHistoryDataUnitType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    业务编码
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
  [N].descriptionCn
    string    中文描述
  [N].descriptionEn
    string    英文描述
  [N].disableFlag
    boolean    失效标识
  [N].disabledTime.date
    integer    -
  [N].disabledTime.day
    integer    -
  [N].disabledTime.hours
    integer    -
  [N].disabledTime.minutes
    integer    -
  [N].disabledTime.month
    integer    -
  [N].disabledTime.nanos
    integer    -
  [N].disabledTime.seconds
    integer    -
  [N].disabledTime.time
    integer    -
  [N].disabledTime.timezoneOffset
    integer    -
  [N].disabledTime.year
    integer    -
  [N].enabledTime.date
    integer    -
  [N].enabledTime.day
    integer    -
  [N].enabledTime.hours
    integer    -
  [N].enabledTime.minutes
    integer    -
  [N].enabledTime.month
    integer    -
  [N].enabledTime.nanos
    integer    -
  [N].enabledTime.seconds
    integer    -
  [N].enabledTime.time
    integer    -
  [N].enabledTime.timezoneOffset
    integer    -
  [N].enabledTime.year
    integer    -
  [N].expirationTime.date
    integer    -
  [N].expirationTime.day
    integer    -
  [N].expirationTime.hours
    integer    -
  [N].expirationTime.minutes
    integer    -
  [N].expirationTime.month
    integer    -
  [N].expirationTime.nanos
    integer    -
  [N].expirationTime.seconds
    integer    -
  [N].expirationTime.time
    integer    -
  [N].expirationTime.timezoneOffset
    integer    -
  [N].expirationTime.year
    integer    -
  [N].extAttrMap
    object    -
  [N].extAttrs.[N].className
    string    类名
  [N].extAttrs.[N].createTime.date
    integer    -
  [N].extAttrs.[N].createTime.day
    integer    -
  [N].extAttrs.[N].createTime.hours
    integer    -
  [N].extAttrs.[N].createTime.minutes
    integer    -
  [N].extAttrs.[N].createTime.month
    integer    -
  [N].extAttrs.[N].createTime.nanos
    integer    -
  [N].extAttrs.[N].createTime.seconds
    integer    -
  [N].extAttrs.[N].createTime.time
    integer    -
  [N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].createTime.year
    integer    -
  [N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].id
    integer    ID
  [N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].name
    string    名称
  [N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.className
    string    类名
  [N].extAttrs.[N].tenant.code
    string    租户编码
  [N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].extAttrs.[N].tenant.description
    string    描述
  [N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].extAttrs.[N].tenant.id
    integer    ID
  [N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.name
    string    名称
  [N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].extAttrs.[N].type
    string    类型
  [N].extAttrs.[N].value
    object    值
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
  [N].measuringUnitList.[N].basicUnit
    boolean    基本单位
  [N].measuringUnitList.[N].businessCode
    string    业务编码
  [N].measuringUnitList.[N].className
    string    类名称
  [N].measuringUnitList.[N].conversionRate
    string    换算率
  [N].measuringUnitList.[N].createTime.date
    integer    -
  [N].measuringUnitList.[N].createTime.day
    integer    -
  [N].measuringUnitList.[N].createTime.hours
    integer    -
  [N].measuringUnitList.[N].createTime.minutes
    integer    -
  [N].measuringUnitList.[N].createTime.month
    integer    -
  [N].measuringUnitList.[N].createTime.nanos
    integer    -
  [N].measuringUnitList.[N].createTime.seconds
    integer    -
  [N].measuringUnitList.[N].createTime.time
    integer    -
  [N].measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].createTime.year
    integer    -
  [N].measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].measuringUnitList.[N].descriptionCn
    string    中文描述
  [N].measuringUnitList.[N].descriptionEn
    string    英文描述
  [N].measuringUnitList.[N].disableFlag
    boolean    失效标识
  [N].measuringUnitList.[N].disabledTime.date
    integer    -
  [N].measuringUnitList.[N].disabledTime.day
    integer    -
  [N].measuringUnitList.[N].disabledTime.hours
    integer    -
  [N].measuringUnitList.[N].disabledTime.minutes
    integer    -
  [N].measuringUnitList.[N].disabledTime.month
    integer    -
  [N].measuringUnitList.[N].disabledTime.nanos
    integer    -
  [N].measuringUnitList.[N].disabledTime.seconds
    integer    -
  [N].measuringUnitList.[N].disabledTime.time
    integer    -
  [N].measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].disabledTime.year
    integer    -
  [N].measuringUnitList.[N].enabledTime.date
    integer    -
  [N].measuringUnitList.[N].enabledTime.day
    integer    -
  [N].measuringUnitList.[N].enabledTime.hours
    integer    -
  [N].measuringUnitList.[N].enabledTime.minutes
    integer    -
  [N].measuringUnitList.[N].enabledTime.month
    integer    -
  [N].measuringUnitList.[N].enabledTime.nanos
    integer    -
  [N].measuringUnitList.[N].enabledTime.seconds
    integer    -
  [N].measuringUnitList.[N].enabledTime.time
    integer    -
  [N].measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].enabledTime.year
    integer    -
  [N].measuringUnitList.[N].expirationTime.date
    integer    -
  [N].measuringUnitList.[N].expirationTime.day
    integer    -
  [N].measuringUnitList.[N].expirationTime.hours
    integer    -
  [N].measuringUnitList.[N].expirationTime.minutes
    integer    -
  [N].measuringUnitList.[N].expirationTime.month
    integer    -
  [N].measuringUnitList.[N].expirationTime.nanos
    integer    -
  [N].measuringUnitList.[N].expirationTime.seconds
    integer    -
  [N].measuringUnitList.[N].expirationTime.time
    integer    -
  [N].measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].expirationTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrMap
    object    -
  [N].measuringUnitList.[N].extAttrs.[N].className
    string    类名
  [N].measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].name
    string    名称
  [N].measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  [N].measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  [N].measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  [N].measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  [N].measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].measuringUnitList.[N].extAttrs.[N].type
    string    类型
  [N].measuringUnitList.[N].extAttrs.[N].value
    object    值
  [N].measuringUnitList.[N].id
    integer    ID
  [N].measuringUnitList.[N].lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  [N].measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].measuringUnitList.[N].name
    string    名称
  [N].measuringUnitList.[N].nameEn
    string    英文名称
  [N].measuringUnitList.[N].rdmDeleteFlag
    integer    删除标志
  [N].measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].rdmOperationType
    string    操作类型，用于存储MONGO
  [N].measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].tenant.className
    string    类名称
  [N].measuringUnitList.[N].tenant.code
    string    租户编码
  [N].measuringUnitList.[N].tenant.createTime.date
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.day
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.hours
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.month
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.time
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].tenant.createTime.year
    integer    -
  [N].measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].measuringUnitList.[N].tenant.description
    string    描述
  [N].measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  [N].measuringUnitList.[N].tenant.id
    integer    ID
  [N].measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  [N].measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].measuringUnitList.[N].tenant.name
    string    名称
  [N].measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    删除标志
  [N].measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].measuringUnitList.[N].tenant.rdmOperationType
    string    操作类型，用于存储MONGO
  [N].measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  [N].measuringUnitList.[N].unitSymbol
    string    单位符号
  [N].measuringUnitList.[N].unitType.clazz
    string    类名称
  [N].measuringUnitList.[N].unitType.id
    integer    ID
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].rdmDeleteFlag
    integer    删除标志
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmOperationType
    string    操作类型，用于存储MONGO
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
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
  [N].unitGbFlag
    boolean    是否国标单位
  [N].unitTypeCode
    string    单位分类编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
