# PatchCreateLegalValue

batchCreate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LegalValue/batchCreate`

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
  --params.[N].category
    optional    string    body    分类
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
    optional    string    body    创建者
  --params.[N].description
    optional    string    body    注释
  --params.[N].descriptionEn
    optional    string    body    英文描述
  --params.[N].disableFlag
    optional    boolean    body    失效标识
  --params.[N].disabledTime.date
    optional    integer    body    -
  --params.[N].disabledTime.hours
    optional    integer    body    -
  --params.[N].disabledTime.minutes
    optional    integer    body    -
  --params.[N].disabledTime.month
    optional    integer    body    -
  --params.[N].disabledTime.nanos
    optional    integer    body    -
  --params.[N].disabledTime.seconds
    optional    integer    body    -
  --params.[N].disabledTime.time
    optional    integer    body    -
  --params.[N].disabledTime.year
    optional    integer    body    -
  --params.[N].enabledTime.date
    optional    integer    body    -
  --params.[N].enabledTime.hours
    optional    integer    body    -
  --params.[N].enabledTime.minutes
    optional    integer    body    -
  --params.[N].enabledTime.month
    optional    integer    body    -
  --params.[N].enabledTime.nanos
    optional    integer    body    -
  --params.[N].enabledTime.seconds
    optional    integer    body    -
  --params.[N].enabledTime.time
    optional    integer    body    -
  --params.[N].enabledTime.year
    optional    integer    body    -
  --params.[N].id
    optional    integer    body    ID
  --params.[N].kiaguid
    optional    string    body    关键信息资产ID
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
  --params.[N].legalValueType.clazz
    optional    string    body    类名称
  --params.[N].legalValueType.id
    optional    integer    body    ID
  --params.[N].modifier
    optional    string    body    修改人
  --params.[N].name
    optional    string    body    名称
  --params.[N].nameEn
    optional    string    body    英文名称
  --params.[N].order
    optional    integer    body    序列号
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].value
    optional    string    body    合法值
```

## 请求示例

1. 执行 `hcloud IDT PatchCreateLegalValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchCreateLegalValue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "category": "value",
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
        "description": "value",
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
        "id": 1,
        "kiaguid": "value",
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
        "legalValueType": {
          "clazz": "value",
          "id": 1
        },
        "modifier": "value",
        "name": "value",
        "nameEn": "value",
        "order": 1,
        "rdmExtensionType": "value",
        "securityLevel": "value",
        "tenant": {
          "clazz": "value",
          "id": 1
        },
        "value": "value"
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchCreateLegalValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].category
    string    分类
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
    string    描述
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
  [N].id
    integer    ID
  [N].kiaguid
    string    KIA密级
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
  [N].legalValueType.businessCode
    string    合法值类型的业务编码
  [N].legalValueType.className
    string    类名
  [N].legalValueType.createTime.date
    integer    -
  [N].legalValueType.createTime.day
    integer    -
  [N].legalValueType.createTime.hours
    integer    -
  [N].legalValueType.createTime.minutes
    integer    -
  [N].legalValueType.createTime.month
    integer    -
  [N].legalValueType.createTime.nanos
    integer    -
  [N].legalValueType.createTime.seconds
    integer    -
  [N].legalValueType.createTime.time
    integer    -
  [N].legalValueType.createTime.timezoneOffset
    integer    -
  [N].legalValueType.createTime.year
    integer    -
  [N].legalValueType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].legalValueType.description
    string    描述
  [N].legalValueType.descriptionEn
    string    英文描述
  [N].legalValueType.id
    integer    ID
  [N].legalValueType.kiaguid
    string    KIA密级
  [N].legalValueType.lastUpdateTime.date
    integer    -
  [N].legalValueType.lastUpdateTime.day
    integer    -
  [N].legalValueType.lastUpdateTime.hours
    integer    -
  [N].legalValueType.lastUpdateTime.minutes
    integer    -
  [N].legalValueType.lastUpdateTime.month
    integer    -
  [N].legalValueType.lastUpdateTime.nanos
    integer    -
  [N].legalValueType.lastUpdateTime.seconds
    integer    -
  [N].legalValueType.lastUpdateTime.time
    integer    -
  [N].legalValueType.lastUpdateTime.timezoneOffset
    integer    -
  [N].legalValueType.lastUpdateTime.year
    integer    -
  [N].legalValueType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].legalValueType.name
    string    名称
  [N].legalValueType.nameEn
    string    英文名称
  [N].legalValueType.rdmDeleteFlag
    integer    是否删除标识
  [N].legalValueType.rdmExtensionType
    string    扩展类型
  [N].legalValueType.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].legalValueType.securityLevel
    string    安全密级
  [N].legalValueType.tenant.className
    string    类名
  [N].legalValueType.tenant.code
    string    租户编码
  [N].legalValueType.tenant.createTime.date
    integer    -
  [N].legalValueType.tenant.createTime.day
    integer    -
  [N].legalValueType.tenant.createTime.hours
    integer    -
  [N].legalValueType.tenant.createTime.minutes
    integer    -
  [N].legalValueType.tenant.createTime.month
    integer    -
  [N].legalValueType.tenant.createTime.nanos
    integer    -
  [N].legalValueType.tenant.createTime.seconds
    integer    -
  [N].legalValueType.tenant.createTime.time
    integer    -
  [N].legalValueType.tenant.createTime.timezoneOffset
    integer    -
  [N].legalValueType.tenant.createTime.year
    integer    -
  [N].legalValueType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].legalValueType.tenant.dataSource
    string    租户使用的数据源名称
  [N].legalValueType.tenant.description
    string    描述
  [N].legalValueType.tenant.disableFlag
    boolean    失效标识
  [N].legalValueType.tenant.id
    integer    ID
  [N].legalValueType.tenant.kiaguid
    string    KIA密级
  [N].legalValueType.tenant.lastUpdateTime.date
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.day
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.hours
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.minutes
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.month
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.nanos
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.seconds
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.time
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].legalValueType.tenant.lastUpdateTime.year
    integer    -
  [N].legalValueType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].legalValueType.tenant.name
    string    名称
  [N].legalValueType.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].legalValueType.tenant.rdmExtensionType
    string    扩展类型
  [N].legalValueType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].legalValueType.tenant.securityLevel
    string    安全密级
  [N].legalValueType.type
    string    类型
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].order
    integer    序列号
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].securityLevel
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
  [N].value
    string    合法值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "category": "string",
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
    "legalValueType": {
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
      "description": "string",
      "descriptionEn": "string",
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
      "nameEn": "string",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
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
      "type": "string"
    },
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "order": 0,
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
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
    "value": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
