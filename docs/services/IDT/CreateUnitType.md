# CreateUnitType

根据对象入参批量创建实例数据

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/UnitType/create`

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
  --params.businessCode
    optional    string    body    业务编码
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
  --params.descriptionCn
    optional    string    body    中文描述
  --params.descriptionEn
    optional    string    body    英文描述
  --params.disableFlag
    optional    boolean    body    失效标识
  --params.disabledTime.date
    optional    integer    body    -
  --params.disabledTime.hours
    optional    integer    body    -
  --params.disabledTime.minutes
    optional    integer    body    -
  --params.disabledTime.month
    optional    integer    body    -
  --params.disabledTime.nanos
    optional    integer    body    -
  --params.disabledTime.seconds
    optional    integer    body    -
  --params.disabledTime.time
    optional    integer    body    -
  --params.disabledTime.year
    optional    integer    body    -
  --params.enabledTime.date
    optional    integer    body    -
  --params.enabledTime.hours
    optional    integer    body    -
  --params.enabledTime.minutes
    optional    integer    body    -
  --params.enabledTime.month
    optional    integer    body    -
  --params.enabledTime.nanos
    optional    integer    body    -
  --params.enabledTime.seconds
    optional    integer    body    -
  --params.enabledTime.time
    optional    integer    body    -
  --params.enabledTime.year
    optional    integer    body    -
  --params.expirationTime.date
    optional    integer    body    -
  --params.expirationTime.hours
    optional    integer    body    -
  --params.expirationTime.minutes
    optional    integer    body    -
  --params.expirationTime.month
    optional    integer    body    -
  --params.expirationTime.nanos
    optional    integer    body    -
  --params.expirationTime.seconds
    optional    integer    body    -
  --params.expirationTime.time
    optional    integer    body    -
  --params.expirationTime.year
    optional    integer    body    -
  --params.extAttrMap
    optional    object    body    -
  --params.extAttrs.[N].name
    optional    string    body    名称
  --params.extAttrs.[N].value
    optional    object    body    值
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
  --params.measuringUnitList.[N].basicUnit
    optional    boolean    body    基本单位
  --params.measuringUnitList.[N].businessCode
    optional    string    body    业务编码
  --params.measuringUnitList.[N].conversionRate
    optional    string    body    换算率
  --params.measuringUnitList.[N].createTime.date
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.hours
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.minutes
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.month
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.nanos
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.seconds
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.time
    optional    integer    body    -
  --params.measuringUnitList.[N].createTime.year
    optional    integer    body    -
  --params.measuringUnitList.[N].creator
    optional    string    body    创建者
  --params.measuringUnitList.[N].descriptionCn
    optional    string    body    中文描述
  --params.measuringUnitList.[N].descriptionEn
    optional    string    body    英文描述
  --params.measuringUnitList.[N].disableFlag
    optional    boolean    body    失效标识
  --params.measuringUnitList.[N].disabledTime.date
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.hours
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.minutes
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.month
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.nanos
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.seconds
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.time
    optional    integer    body    -
  --params.measuringUnitList.[N].disabledTime.year
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.date
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.hours
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.minutes
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.month
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.nanos
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.seconds
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.time
    optional    integer    body    -
  --params.measuringUnitList.[N].enabledTime.year
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.date
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.hours
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.minutes
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.month
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.nanos
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.seconds
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.time
    optional    integer    body    -
  --params.measuringUnitList.[N].expirationTime.year
    optional    integer    body    -
  --params.measuringUnitList.[N].extAttrMap
    optional    object    body    -
  --params.measuringUnitList.[N].extAttrs.[N].name
    optional    string    body    名称
  --params.measuringUnitList.[N].extAttrs.[N].value
    optional    object    body    值
  --params.measuringUnitList.[N].id
    optional    integer    body    ID
  --params.measuringUnitList.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.measuringUnitList.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.measuringUnitList.[N].measuringUnitCode
    optional    string    body    计量单位编码
  --params.measuringUnitList.[N].modifier
    optional    string    body    修改人
  --params.measuringUnitList.[N].name
    optional    string    body    名称
  --params.measuringUnitList.[N].nameEn
    optional    string    body    英文名称
  --params.measuringUnitList.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.measuringUnitList.[N].tenant.clazz
    optional    string    body    类名称
  --params.measuringUnitList.[N].tenant.id
    optional    integer    body    ID
  --params.measuringUnitList.[N].unitSymbol
    optional    string    body    单位符号
  --params.measuringUnitList.[N].unitType.clazz
    optional    string    body    类名称
  --params.measuringUnitList.[N].unitType.id
    optional    integer    body    ID
  --params.modifier
    optional    string    body    修改人
  --params.name
    optional    string    body    名称
  --params.nameEn
    optional    string    body    英文名称
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
  --params.unitGbFlag
    optional    boolean    body    是否国标单位
  --params.unitTypeCode
    optional    string    body    单位分类编码
```

## 请求示例

1. 执行 `hcloud IDT CreateUnitType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateUnitType --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "businessCode": "value",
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
      "descriptionCn": "value",
      "descriptionEn": "value",
      "disableFlag": true,
      "disabledTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "enabledTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "expirationTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "extAttrMap": "value",
      "extAttrs": [
        {
          "name": "value",
          "value": "value"
        }
      ],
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
      "measuringUnitList": [
        {
          "basicUnit": true,
          "businessCode": "value",
          "conversionRate": "value",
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
          "descriptionCn": "value",
          "descriptionEn": "value",
          "disableFlag": true,
          "disabledTime": {
            "date": 1,
            "hours": 1,
            "minutes": 1,
            "month": 1,
            "nanos": 1,
            "seconds": 1,
            "time": 1,
            "year": 1
          },
          "enabledTime": {
            "date": 1,
            "hours": 1,
            "minutes": 1,
            "month": 1,
            "nanos": 1,
            "seconds": 1,
            "time": 1,
            "year": 1
          },
          "expirationTime": {
            "date": 1,
            "hours": 1,
            "minutes": 1,
            "month": 1,
            "nanos": 1,
            "seconds": 1,
            "time": 1,
            "year": 1
          },
          "extAttrMap": "value",
          "extAttrs": [
            {
              "name": "value",
              "value": "value"
            }
          ],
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
          "measuringUnitCode": "value",
          "modifier": "value",
          "name": "value",
          "nameEn": "value",
          "rdmExtensionType": "value",
          "tenant": {
            "clazz": "value",
            "id": 1
          },
          "unitSymbol": "value",
          "unitType": {
            "clazz": "value",
            "id": 1
          }
        }
      ],
      "modifier": "value",
      "name": "value",
      "nameEn": "value",
      "rdmExtensionType": "value",
      "tenant": {
        "clazz": "value",
        "id": 1
      },
      "unitGbFlag": true,
      "unitTypeCode": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT CreateUnitType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  businessCode
    string    业务编码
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
  descriptionCn
    string    中文描述
  descriptionEn
    string    英文描述
  disableFlag
    boolean    失效标识
  disabledTime.date
    integer    -
  disabledTime.day
    integer    -
  disabledTime.hours
    integer    -
  disabledTime.minutes
    integer    -
  disabledTime.month
    integer    -
  disabledTime.nanos
    integer    -
  disabledTime.seconds
    integer    -
  disabledTime.time
    integer    -
  disabledTime.timezoneOffset
    integer    -
  disabledTime.year
    integer    -
  enabledTime.date
    integer    -
  enabledTime.day
    integer    -
  enabledTime.hours
    integer    -
  enabledTime.minutes
    integer    -
  enabledTime.month
    integer    -
  enabledTime.nanos
    integer    -
  enabledTime.seconds
    integer    -
  enabledTime.time
    integer    -
  enabledTime.timezoneOffset
    integer    -
  enabledTime.year
    integer    -
  expirationTime.date
    integer    -
  expirationTime.day
    integer    -
  expirationTime.hours
    integer    -
  expirationTime.minutes
    integer    -
  expirationTime.month
    integer    -
  expirationTime.nanos
    integer    -
  expirationTime.seconds
    integer    -
  expirationTime.time
    integer    -
  expirationTime.timezoneOffset
    integer    -
  expirationTime.year
    integer    -
  extAttrMap
    object    -
  extAttrs.[N].className
    string    类名
  extAttrs.[N].createTime.date
    integer    -
  extAttrs.[N].createTime.day
    integer    -
  extAttrs.[N].createTime.hours
    integer    -
  extAttrs.[N].createTime.minutes
    integer    -
  extAttrs.[N].createTime.month
    integer    -
  extAttrs.[N].createTime.nanos
    integer    -
  extAttrs.[N].createTime.seconds
    integer    -
  extAttrs.[N].createTime.time
    integer    -
  extAttrs.[N].createTime.timezoneOffset
    integer    -
  extAttrs.[N].createTime.year
    integer    -
  extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].id
    integer    ID
  extAttrs.[N].lastUpdateTime.date
    integer    -
  extAttrs.[N].lastUpdateTime.day
    integer    -
  extAttrs.[N].lastUpdateTime.hours
    integer    -
  extAttrs.[N].lastUpdateTime.minutes
    integer    -
  extAttrs.[N].lastUpdateTime.month
    integer    -
  extAttrs.[N].lastUpdateTime.nanos
    integer    -
  extAttrs.[N].lastUpdateTime.seconds
    integer    -
  extAttrs.[N].lastUpdateTime.time
    integer    -
  extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  extAttrs.[N].lastUpdateTime.year
    integer    -
  extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].name
    string    名称
  extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  extAttrs.[N].rdmExtensionType
    string    扩展类型
  extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  extAttrs.[N].tenant.className
    string    类名
  extAttrs.[N].tenant.code
    string    租户编码
  extAttrs.[N].tenant.createTime.date
    integer    -
  extAttrs.[N].tenant.createTime.day
    integer    -
  extAttrs.[N].tenant.createTime.hours
    integer    -
  extAttrs.[N].tenant.createTime.minutes
    integer    -
  extAttrs.[N].tenant.createTime.month
    integer    -
  extAttrs.[N].tenant.createTime.nanos
    integer    -
  extAttrs.[N].tenant.createTime.seconds
    integer    -
  extAttrs.[N].tenant.createTime.time
    integer    -
  extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  extAttrs.[N].tenant.createTime.year
    integer    -
  extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  extAttrs.[N].tenant.description
    string    描述
  extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  extAttrs.[N].tenant.id
    integer    ID
  extAttrs.[N].tenant.kiaguid
    string    KIA密级
  extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].tenant.name
    string    名称
  extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  extAttrs.[N].tenant.securityLevel
    string    安全密级
  extAttrs.[N].type
    string    类型
  extAttrs.[N].value
    object    值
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
  measuringUnitList.[N].basicUnit
    boolean    基本单位
  measuringUnitList.[N].businessCode
    string    业务编码
  measuringUnitList.[N].className
    string    类名
  measuringUnitList.[N].conversionRate
    string    换算率
  measuringUnitList.[N].createTime.date
    integer    -
  measuringUnitList.[N].createTime.day
    integer    -
  measuringUnitList.[N].createTime.hours
    integer    -
  measuringUnitList.[N].createTime.minutes
    integer    -
  measuringUnitList.[N].createTime.month
    integer    -
  measuringUnitList.[N].createTime.nanos
    integer    -
  measuringUnitList.[N].createTime.seconds
    integer    -
  measuringUnitList.[N].createTime.time
    integer    -
  measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  measuringUnitList.[N].createTime.year
    integer    -
  measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].descriptionCn
    string    中文描述
  measuringUnitList.[N].descriptionEn
    string    英文描述
  measuringUnitList.[N].disableFlag
    boolean    失效标识
  measuringUnitList.[N].disabledTime.date
    integer    -
  measuringUnitList.[N].disabledTime.day
    integer    -
  measuringUnitList.[N].disabledTime.hours
    integer    -
  measuringUnitList.[N].disabledTime.minutes
    integer    -
  measuringUnitList.[N].disabledTime.month
    integer    -
  measuringUnitList.[N].disabledTime.nanos
    integer    -
  measuringUnitList.[N].disabledTime.seconds
    integer    -
  measuringUnitList.[N].disabledTime.time
    integer    -
  measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  measuringUnitList.[N].disabledTime.year
    integer    -
  measuringUnitList.[N].enabledTime.date
    integer    -
  measuringUnitList.[N].enabledTime.day
    integer    -
  measuringUnitList.[N].enabledTime.hours
    integer    -
  measuringUnitList.[N].enabledTime.minutes
    integer    -
  measuringUnitList.[N].enabledTime.month
    integer    -
  measuringUnitList.[N].enabledTime.nanos
    integer    -
  measuringUnitList.[N].enabledTime.seconds
    integer    -
  measuringUnitList.[N].enabledTime.time
    integer    -
  measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  measuringUnitList.[N].enabledTime.year
    integer    -
  measuringUnitList.[N].expirationTime.date
    integer    -
  measuringUnitList.[N].expirationTime.day
    integer    -
  measuringUnitList.[N].expirationTime.hours
    integer    -
  measuringUnitList.[N].expirationTime.minutes
    integer    -
  measuringUnitList.[N].expirationTime.month
    integer    -
  measuringUnitList.[N].expirationTime.nanos
    integer    -
  measuringUnitList.[N].expirationTime.seconds
    integer    -
  measuringUnitList.[N].expirationTime.time
    integer    -
  measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  measuringUnitList.[N].expirationTime.year
    integer    -
  measuringUnitList.[N].extAttrMap
    object    -
  measuringUnitList.[N].extAttrs.[N].className
    string    类名
  measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].extAttrs.[N].name
    string    名称
  measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  measuringUnitList.[N].extAttrs.[N].type
    string    类型
  measuringUnitList.[N].extAttrs.[N].value
    object    值
  measuringUnitList.[N].id
    integer    ID
  measuringUnitList.[N].lastUpdateTime.date
    integer    -
  measuringUnitList.[N].lastUpdateTime.day
    integer    -
  measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  measuringUnitList.[N].lastUpdateTime.month
    integer    -
  measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  measuringUnitList.[N].lastUpdateTime.time
    integer    -
  measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  measuringUnitList.[N].lastUpdateTime.year
    integer    -
  measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].name
    string    名称
  measuringUnitList.[N].nameEn
    string    英文名称
  measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnitList.[N].tenant.className
    string    类名
  measuringUnitList.[N].tenant.code
    string    租户编码
  measuringUnitList.[N].tenant.createTime.date
    integer    -
  measuringUnitList.[N].tenant.createTime.day
    integer    -
  measuringUnitList.[N].tenant.createTime.hours
    integer    -
  measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  measuringUnitList.[N].tenant.createTime.month
    integer    -
  measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  measuringUnitList.[N].tenant.createTime.time
    integer    -
  measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  measuringUnitList.[N].tenant.createTime.year
    integer    -
  measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  measuringUnitList.[N].tenant.description
    string    描述
  measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  measuringUnitList.[N].tenant.id
    integer    ID
  measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnitList.[N].tenant.name
    string    名称
  measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  measuringUnitList.[N].unitSymbol
    string    单位符号
  measuringUnitList.[N].unitType.clazz
    string    类名称
  measuringUnitList.[N].unitType.id
    integer    ID
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameEn
    string    英文名称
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
  unitGbFlag
    boolean    是否国标单位
  unitTypeCode
    string    单位分类编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
