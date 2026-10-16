# ShowLegalValue

get

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LegalValue/get`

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
  --params.decrypt
    optional    boolean    body    加密
  --params.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT ShowLegalValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ShowLegalValue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "decrypt": true,
      "id": 1
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ShowLegalValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category
    string    分类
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
  description
    string    描述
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
  id
    integer    ID
  kiaguid
    string    KIA密级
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
  legalValueType.businessCode
    string    合法值类型的业务编码
  legalValueType.className
    string    类名
  legalValueType.createTime.date
    integer    -
  legalValueType.createTime.day
    integer    -
  legalValueType.createTime.hours
    integer    -
  legalValueType.createTime.minutes
    integer    -
  legalValueType.createTime.month
    integer    -
  legalValueType.createTime.nanos
    integer    -
  legalValueType.createTime.seconds
    integer    -
  legalValueType.createTime.time
    integer    -
  legalValueType.createTime.timezoneOffset
    integer    -
  legalValueType.createTime.year
    integer    -
  legalValueType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  legalValueType.description
    string    描述
  legalValueType.descriptionEn
    string    英文描述
  legalValueType.id
    integer    ID
  legalValueType.kiaguid
    string    KIA密级
  legalValueType.lastUpdateTime.date
    integer    -
  legalValueType.lastUpdateTime.day
    integer    -
  legalValueType.lastUpdateTime.hours
    integer    -
  legalValueType.lastUpdateTime.minutes
    integer    -
  legalValueType.lastUpdateTime.month
    integer    -
  legalValueType.lastUpdateTime.nanos
    integer    -
  legalValueType.lastUpdateTime.seconds
    integer    -
  legalValueType.lastUpdateTime.time
    integer    -
  legalValueType.lastUpdateTime.timezoneOffset
    integer    -
  legalValueType.lastUpdateTime.year
    integer    -
  legalValueType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  legalValueType.name
    string    名称
  legalValueType.nameEn
    string    英文名称
  legalValueType.rdmDeleteFlag
    integer    是否删除标识
  legalValueType.rdmExtensionType
    string    扩展类型
  legalValueType.rdmVersion
    integer    系统版本，用于存储MONGO
  legalValueType.securityLevel
    string    安全密级
  legalValueType.tenant.className
    string    类名
  legalValueType.tenant.code
    string    租户编码
  legalValueType.tenant.createTime.date
    integer    -
  legalValueType.tenant.createTime.day
    integer    -
  legalValueType.tenant.createTime.hours
    integer    -
  legalValueType.tenant.createTime.minutes
    integer    -
  legalValueType.tenant.createTime.month
    integer    -
  legalValueType.tenant.createTime.nanos
    integer    -
  legalValueType.tenant.createTime.seconds
    integer    -
  legalValueType.tenant.createTime.time
    integer    -
  legalValueType.tenant.createTime.timezoneOffset
    integer    -
  legalValueType.tenant.createTime.year
    integer    -
  legalValueType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  legalValueType.tenant.dataSource
    string    租户使用的数据源名称
  legalValueType.tenant.description
    string    描述
  legalValueType.tenant.disableFlag
    boolean    失效标识
  legalValueType.tenant.id
    integer    ID
  legalValueType.tenant.kiaguid
    string    KIA密级
  legalValueType.tenant.lastUpdateTime.date
    integer    -
  legalValueType.tenant.lastUpdateTime.day
    integer    -
  legalValueType.tenant.lastUpdateTime.hours
    integer    -
  legalValueType.tenant.lastUpdateTime.minutes
    integer    -
  legalValueType.tenant.lastUpdateTime.month
    integer    -
  legalValueType.tenant.lastUpdateTime.nanos
    integer    -
  legalValueType.tenant.lastUpdateTime.seconds
    integer    -
  legalValueType.tenant.lastUpdateTime.time
    integer    -
  legalValueType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  legalValueType.tenant.lastUpdateTime.year
    integer    -
  legalValueType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  legalValueType.tenant.name
    string    名称
  legalValueType.tenant.rdmDeleteFlag
    integer    是否删除标识
  legalValueType.tenant.rdmExtensionType
    string    扩展类型
  legalValueType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  legalValueType.tenant.securityLevel
    string    安全密级
  legalValueType.type
    string    类型
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameEn
    string    英文名称
  order
    integer    序列号
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  securityLevel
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
  value
    string    合法值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
