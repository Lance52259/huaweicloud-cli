# UpdateTagLink

update

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/TagLink/update`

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
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. 执行 `hcloud IDT UpdateTagLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateTagLink --skeleton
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
      "needSetNullAttrs": [
        {}
      ],
      "rdmExtensionType": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT UpdateTagLink --cli-profile=profileName --cli-jsonInput=request.json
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
    string    描述
  source.group.className
    string    类名
  source.group.color.alias
    string    -
  source.group.color.cnName
    string    -
  source.group.color.code
    string    -
  source.group.color.enName
    string    -
  source.group.createTime.date
    integer    -
  source.group.createTime.day
    integer    -
  source.group.createTime.hours
    integer    -
  source.group.createTime.minutes
    integer    -
  source.group.createTime.month
    integer    -
  source.group.createTime.nanos
    integer    -
  source.group.createTime.seconds
    integer    -
  source.group.createTime.time
    integer    -
  source.group.createTime.timezoneOffset
    integer    -
  source.group.createTime.year
    integer    -
  source.group.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.group.description
    string    描述
  source.group.fullPath
    string    用于存储当前节点全路径
  source.group.id
    integer    ID
  source.group.kiaguid
    string    KIA密级
  source.group.lastUpdateTime.date
    integer    -
  source.group.lastUpdateTime.day
    integer    -
  source.group.lastUpdateTime.hours
    integer    -
  source.group.lastUpdateTime.minutes
    integer    -
  source.group.lastUpdateTime.month
    integer    -
  source.group.lastUpdateTime.nanos
    integer    -
  source.group.lastUpdateTime.seconds
    integer    -
  source.group.lastUpdateTime.time
    integer    -
  source.group.lastUpdateTime.timezoneOffset
    integer    -
  source.group.lastUpdateTime.year
    integer    -
  source.group.leafFlag
    boolean    是否叶子节点
  source.group.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.group.name
    string    名称
  source.group.nameCn
    string    中文名称
  source.group.nameEn
    string    英文名称
  source.group.parentNode.clazz
    string    类名称
  source.group.parentNode.id
    integer    ID
  source.group.rawFullPath
    string    用于存储当前节点原始全路径
  source.group.rdmDeleteFlag
    integer    是否删除标识
  source.group.rdmExtensionType
    string    扩展类型
  source.group.rdmVersion
    integer    系统版本，用于存储MONGO
  source.group.rootNode.clazz
    string    类名称
  source.group.rootNode.id
    integer    ID
  source.group.securityLevel
    string    安全密级
  source.group.tenant.className
    string    类名
  source.group.tenant.code
    string    租户编码
  source.group.tenant.createTime.date
    integer    -
  source.group.tenant.createTime.day
    integer    -
  source.group.tenant.createTime.hours
    integer    -
  source.group.tenant.createTime.minutes
    integer    -
  source.group.tenant.createTime.month
    integer    -
  source.group.tenant.createTime.nanos
    integer    -
  source.group.tenant.createTime.seconds
    integer    -
  source.group.tenant.createTime.time
    integer    -
  source.group.tenant.createTime.timezoneOffset
    integer    -
  source.group.tenant.createTime.year
    integer    -
  source.group.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  source.group.tenant.dataSource
    string    租户使用的数据源名称
  source.group.tenant.description
    string    描述
  source.group.tenant.disableFlag
    boolean    失效标识
  source.group.tenant.id
    integer    ID
  source.group.tenant.kiaguid
    string    KIA密级
  source.group.tenant.lastUpdateTime.date
    integer    -
  source.group.tenant.lastUpdateTime.day
    integer    -
  source.group.tenant.lastUpdateTime.hours
    integer    -
  source.group.tenant.lastUpdateTime.minutes
    integer    -
  source.group.tenant.lastUpdateTime.month
    integer    -
  source.group.tenant.lastUpdateTime.nanos
    integer    -
  source.group.tenant.lastUpdateTime.seconds
    integer    -
  source.group.tenant.lastUpdateTime.time
    integer    -
  source.group.tenant.lastUpdateTime.timezoneOffset
    integer    -
  source.group.tenant.lastUpdateTime.year
    integer    -
  source.group.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.group.tenant.name
    string    名称
  source.group.tenant.rdmDeleteFlag
    integer    是否删除标识
  source.group.tenant.rdmExtensionType
    string    扩展类型
  source.group.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  source.group.tenant.securityLevel
    string    安全密级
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
  source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  source.name
    string    名称
  source.nameCn
    string    中文名称
  source.nameEn
    string    英文名称
  source.rdmDeleteFlag
    integer    是否删除标识
  source.rdmExtensionType
    string    扩展类型
  source.rdmVersion
    integer    系统版本，用于存储MONGO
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
  source.type.alias
    string    -
  source.type.cnName
    string    -
  source.type.code
    string    -
  source.type.enName
    string    -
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
    "group": {
      "className": "string",
      "color": {
        "alias": "string",
        "cnName": "string",
        "code": "string",
        "enName": "string"
      },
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
      "fullPath": "string",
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
      "leafFlag": true,
      "modifier": "string",
      "name": "string",
      "nameCn": "string",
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
      }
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
    "modifier": "string",
    "name": "string",
    "nameCn": "string",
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
    "type": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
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
