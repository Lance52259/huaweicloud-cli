# CreateFolderedLink

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/FolderedLink/create`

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

1. 执行 `hcloud IDT CreateFolderedLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateFolderedLink --skeleton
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
hcloud IDT CreateFolderedLink --cli-profile=profileName --cli-jsonInput=request.json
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
  source.aclEntry
    string    AclEntry
  source.businessCode
    string    编码
  source.className
    string    类名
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
    string    中文描述
  source.descriptionEn
    string    英文描述
  source.disableFlag
    boolean    失效标识
  source.extAttrMap
    object    -
  source.extAttrs.[N].className
    string    类名
  source.extAttrs.[N].createTime.date
    integer    -
  source.extAttrs.[N].createTime.day
    integer    -
  source.extAttrs.[N].createTime.hours
    integer    -
  source.extAttrs.[N].createTime.minutes
    integer    -
  source.extAttrs.[N].createTime.month
    integer    -
  source.extAttrs.[N].createTime.nanos
    integer    -
  source.extAttrs.[N].createTime.seconds
    integer    -
  source.extAttrs.[N].createTime.time
    integer    -
  source.extAttrs.[N].createTime.timezoneOffset
    integer    -
  source.extAttrs.[N].createTime.year
    integer    -
  source.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].id
    integer    ID
  source.extAttrs.[N].lastUpdateTime.date
    integer    -
  source.extAttrs.[N].lastUpdateTime.day
    integer    -
  source.extAttrs.[N].lastUpdateTime.hours
    integer    -
  source.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  source.extAttrs.[N].lastUpdateTime.month
    integer    -
  source.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  source.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  source.extAttrs.[N].lastUpdateTime.time
    integer    -
  source.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  source.extAttrs.[N].lastUpdateTime.year
    integer    -
  source.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].name
    string    名称
  source.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  source.extAttrs.[N].rdmExtensionType
    string    扩展类型
  source.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  source.extAttrs.[N].tenant.className
    string    类名
  source.extAttrs.[N].tenant.code
    string    租户编码
  source.extAttrs.[N].tenant.createTime.date
    integer    -
  source.extAttrs.[N].tenant.createTime.day
    integer    -
  source.extAttrs.[N].tenant.createTime.hours
    integer    -
  source.extAttrs.[N].tenant.createTime.minutes
    integer    -
  source.extAttrs.[N].tenant.createTime.month
    integer    -
  source.extAttrs.[N].tenant.createTime.nanos
    integer    -
  source.extAttrs.[N].tenant.createTime.seconds
    integer    -
  source.extAttrs.[N].tenant.createTime.time
    integer    -
  source.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  source.extAttrs.[N].tenant.createTime.year
    integer    -
  source.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  source.extAttrs.[N].tenant.description
    string    描述
  source.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  source.extAttrs.[N].tenant.id
    integer    ID
  source.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  source.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  source.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.extAttrs.[N].tenant.name
    string    名称
  source.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  source.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  source.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.extAttrs.[N].tenant.securityLevel
    string    安全密级
  source.extAttrs.[N].type
    string    类型
  source.extAttrs.[N].value
    object    值
  source.fullPath
    string    用于存储当前节点全路径
  source.id
    integer    ID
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
  source.leafFlag
    boolean    是否叶子节点
  source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.name
    string    中文名称
  source.nameEn
    string    英文名称
  source.parentNode.clazz
    string    类名称
  source.parentNode.id
    integer    ID
  source.rawFullPath
    string    用于存储当前节点原始全路径
  source.rdmDeleteFlag
    integer    是否删除标识
  source.rdmExtensionType
    string    扩展类型
  source.rdmVersion
    integer    系统版本，用于存储MONGO
  source.rootNode.clazz
    string    类名称
  source.rootNode.id
    integer    ID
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
    string    类别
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
  "source": {
    "aclEntry": "string",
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
    },
    "type": "string"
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
