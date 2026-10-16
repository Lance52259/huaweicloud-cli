# PatchCreateLifecyclePhase

batchCreate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecyclePhase/batchCreate`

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
    optional    string    body    创建者
  --params.[N].description
    optional    string    body    注释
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
  --params.[N].modifier
    optional    string    body    修改人
  --params.[N].name
    optional    string    body    名称
  --params.[N].order
    optional    integer    body    顺序
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].state.clazz
    optional    string    body    类名称
  --params.[N].state.id
    optional    integer    body    ID
  --params.[N].stateMachine.[N]
    optional    array<object>    body    状态机
  --params.[N].template.clazz
    optional    string    body    类名称
  --params.[N].template.id
    optional    integer    body    ID
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT PatchCreateLifecyclePhase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchCreateLifecyclePhase --skeleton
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
        "order": 1,
        "rdmExtensionType": "value",
        "securityLevel": "value",
        "state": {
          "clazz": "value",
          "id": 1
        },
        "stateMachine": [
          {}
        ],
        "template": {
          "clazz": "value",
          "id": 1
        },
        "tenant": {
          "clazz": "value",
          "id": 1
        }
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchCreateLifecyclePhase --cli-profile=profileName --cli-jsonInput=request.json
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
  [N].description
    string    描述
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
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].order
    integer    顺序
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].securityLevel
    string    安全密级
  [N].state.businessCode
    string    编码
  [N].state.className
    string    类名
  [N].state.createTime.date
    integer    -
  [N].state.createTime.day
    integer    -
  [N].state.createTime.hours
    integer    -
  [N].state.createTime.minutes
    integer    -
  [N].state.createTime.month
    integer    -
  [N].state.createTime.nanos
    integer    -
  [N].state.createTime.seconds
    integer    -
  [N].state.createTime.time
    integer    -
  [N].state.createTime.timezoneOffset
    integer    -
  [N].state.createTime.year
    integer    -
  [N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.description
    string    中文描述
  [N].state.descriptionEn
    string    英文描述
  [N].state.disableFlag
    boolean    失效标识
  [N].state.extAttrMap
    object    -
  [N].state.extAttrs.[N].className
    string    类名
  [N].state.extAttrs.[N].createTime.date
    integer    -
  [N].state.extAttrs.[N].createTime.day
    integer    -
  [N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].state.extAttrs.[N].createTime.month
    integer    -
  [N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].state.extAttrs.[N].createTime.time
    integer    -
  [N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].createTime.year
    integer    -
  [N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].id
    integer    ID
  [N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].name
    string    名称
  [N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.extAttrs.[N].tenant.className
    string    类名
  [N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].state.extAttrs.[N].tenant.description
    string    描述
  [N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.extAttrs.[N].tenant.name
    string    名称
  [N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].state.extAttrs.[N].type
    string    类型
  [N].state.extAttrs.[N].value
    object    值
  [N].state.id
    integer    ID
  [N].state.internalName
    string    内部名称
  [N].state.lastUpdateTime.date
    integer    -
  [N].state.lastUpdateTime.day
    integer    -
  [N].state.lastUpdateTime.hours
    integer    -
  [N].state.lastUpdateTime.minutes
    integer    -
  [N].state.lastUpdateTime.month
    integer    -
  [N].state.lastUpdateTime.nanos
    integer    -
  [N].state.lastUpdateTime.seconds
    integer    -
  [N].state.lastUpdateTime.time
    integer    -
  [N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].state.lastUpdateTime.year
    integer    -
  [N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.name
    string    中文名称
  [N].state.nameEn
    string    英文名称
  [N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].state.rdmExtensionType
    string    扩展类型
  [N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.tenant.className
    string    类名
  [N].state.tenant.code
    string    租户编码
  [N].state.tenant.createTime.date
    integer    -
  [N].state.tenant.createTime.day
    integer    -
  [N].state.tenant.createTime.hours
    integer    -
  [N].state.tenant.createTime.minutes
    integer    -
  [N].state.tenant.createTime.month
    integer    -
  [N].state.tenant.createTime.nanos
    integer    -
  [N].state.tenant.createTime.seconds
    integer    -
  [N].state.tenant.createTime.time
    integer    -
  [N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].state.tenant.createTime.year
    integer    -
  [N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].state.tenant.description
    string    描述
  [N].state.tenant.disableFlag
    boolean    失效标识
  [N].state.tenant.id
    integer    ID
  [N].state.tenant.kiaguid
    string    KIA密级
  [N].state.tenant.lastUpdateTime.date
    integer    -
  [N].state.tenant.lastUpdateTime.day
    integer    -
  [N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].state.tenant.lastUpdateTime.month
    integer    -
  [N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].state.tenant.lastUpdateTime.time
    integer    -
  [N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].state.tenant.lastUpdateTime.year
    integer    -
  [N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].state.tenant.name
    string    名称
  [N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].state.tenant.securityLevel
    string    安全密级
  [N].stateMachine.[N]
    array<object>    状态机
  [N].template.clazz
    string    类名称
  [N].template.id
    integer    ID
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
