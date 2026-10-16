# UpdateLifecyclePhase

update

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecyclePhase/update`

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
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.description
    optional    string    body    描述
  --params.id
    optional    integer    body    ID
  --params.kiaguid
    optional    string    body    关键信息资产ID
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
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.name
    optional    string    body    名称
  --params.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.order
    optional    integer    body    顺序
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.securityLevel
    optional    string    body    安全级别
  --params.state.clazz
    optional    string    body    类名称
  --params.state.id
    optional    integer    body    ID
  --params.stateMachine.[N]
    optional    array<object>    body    状态机
```

## 请求示例

1. 执行 `hcloud IDT UpdateLifecyclePhase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateLifecyclePhase --skeleton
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
      "description": "value",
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
      "modifier": "value",
      "name": "value",
      "needSetNullAttrs": [
        {}
      ],
      "order": 1,
      "rdmExtensionType": "value",
      "securityLevel": "value",
      "state": {
        "clazz": "value",
        "id": 1
      },
      "stateMachine": [
        {}
      ]
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT UpdateLifecyclePhase --cli-profile=profileName --cli-jsonInput=request.json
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
  description
    string    描述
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
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  order
    integer    顺序
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  securityLevel
    string    安全密级
  state.businessCode
    string    编码
  state.className
    string    类名
  state.createTime.date
    integer    -
  state.createTime.day
    integer    -
  state.createTime.hours
    integer    -
  state.createTime.minutes
    integer    -
  state.createTime.month
    integer    -
  state.createTime.nanos
    integer    -
  state.createTime.seconds
    integer    -
  state.createTime.time
    integer    -
  state.createTime.timezoneOffset
    integer    -
  state.createTime.year
    integer    -
  state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  state.description
    string    中文描述
  state.descriptionEn
    string    英文描述
  state.disableFlag
    boolean    失效标识
  state.extAttrMap
    object    -
  state.extAttrs.[N].className
    string    类名
  state.extAttrs.[N].createTime.date
    integer    -
  state.extAttrs.[N].createTime.day
    integer    -
  state.extAttrs.[N].createTime.hours
    integer    -
  state.extAttrs.[N].createTime.minutes
    integer    -
  state.extAttrs.[N].createTime.month
    integer    -
  state.extAttrs.[N].createTime.nanos
    integer    -
  state.extAttrs.[N].createTime.seconds
    integer    -
  state.extAttrs.[N].createTime.time
    integer    -
  state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  state.extAttrs.[N].createTime.year
    integer    -
  state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  state.extAttrs.[N].id
    integer    ID
  state.extAttrs.[N].lastUpdateTime.date
    integer    -
  state.extAttrs.[N].lastUpdateTime.day
    integer    -
  state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  state.extAttrs.[N].lastUpdateTime.month
    integer    -
  state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  state.extAttrs.[N].lastUpdateTime.time
    integer    -
  state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  state.extAttrs.[N].lastUpdateTime.year
    integer    -
  state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  state.extAttrs.[N].name
    string    名称
  state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  state.extAttrs.[N].tenant.className
    string    类名
  state.extAttrs.[N].tenant.code
    string    租户编码
  state.extAttrs.[N].tenant.createTime.date
    integer    -
  state.extAttrs.[N].tenant.createTime.day
    integer    -
  state.extAttrs.[N].tenant.createTime.hours
    integer    -
  state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  state.extAttrs.[N].tenant.createTime.month
    integer    -
  state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  state.extAttrs.[N].tenant.createTime.time
    integer    -
  state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  state.extAttrs.[N].tenant.createTime.year
    integer    -
  state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  state.extAttrs.[N].tenant.description
    string    描述
  state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  state.extAttrs.[N].tenant.id
    integer    ID
  state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  state.extAttrs.[N].tenant.name
    string    名称
  state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  state.extAttrs.[N].type
    string    类型
  state.extAttrs.[N].value
    object    值
  state.id
    integer    ID
  state.internalName
    string    内部名称
  state.lastUpdateTime.date
    integer    -
  state.lastUpdateTime.day
    integer    -
  state.lastUpdateTime.hours
    integer    -
  state.lastUpdateTime.minutes
    integer    -
  state.lastUpdateTime.month
    integer    -
  state.lastUpdateTime.nanos
    integer    -
  state.lastUpdateTime.seconds
    integer    -
  state.lastUpdateTime.time
    integer    -
  state.lastUpdateTime.timezoneOffset
    integer    -
  state.lastUpdateTime.year
    integer    -
  state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  state.name
    string    中文名称
  state.nameEn
    string    英文名称
  state.rdmDeleteFlag
    integer    是否删除标识
  state.rdmExtensionType
    string    扩展类型
  state.rdmVersion
    integer    系统版本，用于存储MONGO
  state.tenant.className
    string    类名
  state.tenant.code
    string    租户编码
  state.tenant.createTime.date
    integer    -
  state.tenant.createTime.day
    integer    -
  state.tenant.createTime.hours
    integer    -
  state.tenant.createTime.minutes
    integer    -
  state.tenant.createTime.month
    integer    -
  state.tenant.createTime.nanos
    integer    -
  state.tenant.createTime.seconds
    integer    -
  state.tenant.createTime.time
    integer    -
  state.tenant.createTime.timezoneOffset
    integer    -
  state.tenant.createTime.year
    integer    -
  state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  state.tenant.dataSource
    string    租户使用的数据源名称
  state.tenant.description
    string    描述
  state.tenant.disableFlag
    boolean    失效标识
  state.tenant.id
    integer    ID
  state.tenant.kiaguid
    string    KIA密级
  state.tenant.lastUpdateTime.date
    integer    -
  state.tenant.lastUpdateTime.day
    integer    -
  state.tenant.lastUpdateTime.hours
    integer    -
  state.tenant.lastUpdateTime.minutes
    integer    -
  state.tenant.lastUpdateTime.month
    integer    -
  state.tenant.lastUpdateTime.nanos
    integer    -
  state.tenant.lastUpdateTime.seconds
    integer    -
  state.tenant.lastUpdateTime.time
    integer    -
  state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  state.tenant.lastUpdateTime.year
    integer    -
  state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  state.tenant.name
    string    名称
  state.tenant.rdmDeleteFlag
    integer    是否删除标识
  state.tenant.rdmExtensionType
    string    扩展类型
  state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  state.tenant.securityLevel
    string    安全密级
  stateMachine.[N]
    array<object>    状态机
  template.clazz
    string    类名称
  template.id
    integer    ID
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
  "description": "string",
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
  "order": 0,
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "securityLevel": "string",
  "state": {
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
    "disableFlag": false,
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
    "internalName": "string",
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
  "stateMachine": [
    {}
  ],
  "template": {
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
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
