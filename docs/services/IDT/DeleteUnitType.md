# DeleteUnitType

根据对象入参删除实例数据

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/UnitType/delete`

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
  --params.ids.[N]
    optional    array<integer>    body    ID列表
  --params.modifier
    optional    string    body    处理人
```

## 请求示例

1. 执行 `hcloud IDT DeleteUnitType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT DeleteUnitType --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "ids": [
        {}
      ],
      "modifier": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT DeleteUnitType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  queryViewDTOList.[N].businessCode
    string    业务编码
  queryViewDTOList.[N].className
    string    类名
  queryViewDTOList.[N].createTime.date
    integer    -
  queryViewDTOList.[N].createTime.day
    integer    -
  queryViewDTOList.[N].createTime.hours
    integer    -
  queryViewDTOList.[N].createTime.minutes
    integer    -
  queryViewDTOList.[N].createTime.month
    integer    -
  queryViewDTOList.[N].createTime.nanos
    integer    -
  queryViewDTOList.[N].createTime.seconds
    integer    -
  queryViewDTOList.[N].createTime.time
    integer    -
  queryViewDTOList.[N].createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].createTime.year
    integer    -
  queryViewDTOList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].descriptionCn
    string    中文描述
  queryViewDTOList.[N].descriptionEn
    string    英文描述
  queryViewDTOList.[N].disableFlag
    boolean    失效标识
  queryViewDTOList.[N].disabledTime.date
    integer    -
  queryViewDTOList.[N].disabledTime.day
    integer    -
  queryViewDTOList.[N].disabledTime.hours
    integer    -
  queryViewDTOList.[N].disabledTime.minutes
    integer    -
  queryViewDTOList.[N].disabledTime.month
    integer    -
  queryViewDTOList.[N].disabledTime.nanos
    integer    -
  queryViewDTOList.[N].disabledTime.seconds
    integer    -
  queryViewDTOList.[N].disabledTime.time
    integer    -
  queryViewDTOList.[N].disabledTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].disabledTime.year
    integer    -
  queryViewDTOList.[N].enabledTime.date
    integer    -
  queryViewDTOList.[N].enabledTime.day
    integer    -
  queryViewDTOList.[N].enabledTime.hours
    integer    -
  queryViewDTOList.[N].enabledTime.minutes
    integer    -
  queryViewDTOList.[N].enabledTime.month
    integer    -
  queryViewDTOList.[N].enabledTime.nanos
    integer    -
  queryViewDTOList.[N].enabledTime.seconds
    integer    -
  queryViewDTOList.[N].enabledTime.time
    integer    -
  queryViewDTOList.[N].enabledTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].enabledTime.year
    integer    -
  queryViewDTOList.[N].expirationTime.date
    integer    -
  queryViewDTOList.[N].expirationTime.day
    integer    -
  queryViewDTOList.[N].expirationTime.hours
    integer    -
  queryViewDTOList.[N].expirationTime.minutes
    integer    -
  queryViewDTOList.[N].expirationTime.month
    integer    -
  queryViewDTOList.[N].expirationTime.nanos
    integer    -
  queryViewDTOList.[N].expirationTime.seconds
    integer    -
  queryViewDTOList.[N].expirationTime.time
    integer    -
  queryViewDTOList.[N].expirationTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].expirationTime.year
    integer    -
  queryViewDTOList.[N].extAttrMap
    object    -
  queryViewDTOList.[N].extAttrs.[N].className
    string    类名
  queryViewDTOList.[N].extAttrs.[N].createTime.date
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.day
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.hours
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.minutes
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.month
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.nanos
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.seconds
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.time
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].extAttrs.[N].createTime.year
    integer    -
  queryViewDTOList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].extAttrs.[N].id
    integer    ID
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].extAttrs.[N].name
    string    名称
  queryViewDTOList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].extAttrs.[N].tenant.className
    string    类名
  queryViewDTOList.[N].extAttrs.[N].tenant.code
    string    租户编码
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  queryViewDTOList.[N].extAttrs.[N].tenant.description
    string    描述
  queryViewDTOList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  queryViewDTOList.[N].extAttrs.[N].tenant.id
    integer    ID
  queryViewDTOList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].extAttrs.[N].tenant.name
    string    名称
  queryViewDTOList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  queryViewDTOList.[N].extAttrs.[N].type
    string    类型
  queryViewDTOList.[N].extAttrs.[N].value
    object    值
  queryViewDTOList.[N].id
    integer    ID
  queryViewDTOList.[N].lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].basicUnit
    boolean    基本单位
  queryViewDTOList.[N].measuringUnitList.[N].businessCode
    string    业务编码
  queryViewDTOList.[N].measuringUnitList.[N].className
    string    类名
  queryViewDTOList.[N].measuringUnitList.[N].conversionRate
    string    换算率
  queryViewDTOList.[N].measuringUnitList.[N].createTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].createTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].descriptionCn
    string    中文描述
  queryViewDTOList.[N].measuringUnitList.[N].descriptionEn
    string    英文描述
  queryViewDTOList.[N].measuringUnitList.[N].disableFlag
    boolean    失效标识
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].disabledTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].enabledTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].expirationTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrMap
    object    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].className
    string    类名
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].name
    string    名称
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].type
    string    类型
  queryViewDTOList.[N].measuringUnitList.[N].extAttrs.[N].value
    object    值
  queryViewDTOList.[N].measuringUnitList.[N].id
    integer    ID
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  queryViewDTOList.[N].measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].name
    string    名称
  queryViewDTOList.[N].measuringUnitList.[N].nameEn
    string    英文名称
  queryViewDTOList.[N].measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].measuringUnitList.[N].tenant.className
    string    类名
  queryViewDTOList.[N].measuringUnitList.[N].tenant.code
    string    租户编码
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.createTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  queryViewDTOList.[N].measuringUnitList.[N].tenant.description
    string    描述
  queryViewDTOList.[N].measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  queryViewDTOList.[N].measuringUnitList.[N].tenant.id
    integer    ID
  queryViewDTOList.[N].measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].measuringUnitList.[N].tenant.name
    string    名称
  queryViewDTOList.[N].measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  queryViewDTOList.[N].measuringUnitList.[N].unitSymbol
    string    单位符号
  queryViewDTOList.[N].measuringUnitList.[N].unitType.clazz
    string    类名称
  queryViewDTOList.[N].measuringUnitList.[N].unitType.id
    integer    ID
  queryViewDTOList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].name
    string    名称
  queryViewDTOList.[N].nameEn
    string    英文名称
  queryViewDTOList.[N].rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].tenant.className
    string    类名
  queryViewDTOList.[N].tenant.code
    string    租户编码
  queryViewDTOList.[N].tenant.createTime.date
    integer    -
  queryViewDTOList.[N].tenant.createTime.day
    integer    -
  queryViewDTOList.[N].tenant.createTime.hours
    integer    -
  queryViewDTOList.[N].tenant.createTime.minutes
    integer    -
  queryViewDTOList.[N].tenant.createTime.month
    integer    -
  queryViewDTOList.[N].tenant.createTime.nanos
    integer    -
  queryViewDTOList.[N].tenant.createTime.seconds
    integer    -
  queryViewDTOList.[N].tenant.createTime.time
    integer    -
  queryViewDTOList.[N].tenant.createTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].tenant.createTime.year
    integer    -
  queryViewDTOList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].tenant.dataSource
    string    租户使用的数据源名称
  queryViewDTOList.[N].tenant.description
    string    描述
  queryViewDTOList.[N].tenant.disableFlag
    boolean    失效标识
  queryViewDTOList.[N].tenant.id
    integer    ID
  queryViewDTOList.[N].tenant.kiaguid
    string    KIA密级
  queryViewDTOList.[N].tenant.lastUpdateTime.date
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.day
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.hours
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.minutes
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.month
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.nanos
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.seconds
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.time
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  queryViewDTOList.[N].tenant.lastUpdateTime.year
    integer    -
  queryViewDTOList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  queryViewDTOList.[N].tenant.name
    string    名称
  queryViewDTOList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  queryViewDTOList.[N].tenant.rdmExtensionType
    string    扩展类型
  queryViewDTOList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  queryViewDTOList.[N].tenant.securityLevel
    string    安全密级
  queryViewDTOList.[N].unitGbFlag
    boolean    是否国标单位
  queryViewDTOList.[N].unitTypeCode
    string    单位分类编码
  state
    integer    执行delete返回的结果，-1表示存在引用，删除失败，其他值为dao执行影响行数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "queryViewDTOList": [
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
  ],
  "state": 0
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
