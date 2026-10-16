# UpdateClassificationNodeGroup

update

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/ClassificationNodeGroup/update`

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
  --params.attributes.[N]
    optional    array<object>    body    属性布局列表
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
  --params.name
    optional    string    body    中文名称
  --params.nameEn
    optional    string    body    英文名称
  --params.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.order
    optional    integer    body    排序
  --params.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. 执行 `hcloud IDT UpdateClassificationNodeGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateClassificationNodeGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "attributes": [
        {}
      ],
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
      "name": "value",
      "nameEn": "value",
      "needSetNullAttrs": [
        {}
      ],
      "order": 1,
      "rdmExtensionType": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT UpdateClassificationNodeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attributes.[N]
    array<object>    属性布局列表
  className
    string    类名
  classificationNode.businessCode
    string    编码
  classificationNode.className
    string    类名
  classificationNode.classificationFlag
    string    分类标识
  classificationNode.createTime.date
    integer    -
  classificationNode.createTime.day
    integer    -
  classificationNode.createTime.hours
    integer    -
  classificationNode.createTime.minutes
    integer    -
  classificationNode.createTime.month
    integer    -
  classificationNode.createTime.nanos
    integer    -
  classificationNode.createTime.seconds
    integer    -
  classificationNode.createTime.time
    integer    -
  classificationNode.createTime.timezoneOffset
    integer    -
  classificationNode.createTime.year
    integer    -
  classificationNode.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.description
    string    中文描述
  classificationNode.descriptionEn
    string    英文描述
  classificationNode.disableFlag
    boolean    失效标识
  classificationNode.disabledTime.date
    integer    -
  classificationNode.disabledTime.day
    integer    -
  classificationNode.disabledTime.hours
    integer    -
  classificationNode.disabledTime.minutes
    integer    -
  classificationNode.disabledTime.month
    integer    -
  classificationNode.disabledTime.nanos
    integer    -
  classificationNode.disabledTime.seconds
    integer    -
  classificationNode.disabledTime.time
    integer    -
  classificationNode.disabledTime.timezoneOffset
    integer    -
  classificationNode.disabledTime.year
    integer    -
  classificationNode.enable
    boolean    是否有效
  classificationNode.enabledTime.date
    integer    -
  classificationNode.enabledTime.day
    integer    -
  classificationNode.enabledTime.hours
    integer    -
  classificationNode.enabledTime.minutes
    integer    -
  classificationNode.enabledTime.month
    integer    -
  classificationNode.enabledTime.nanos
    integer    -
  classificationNode.enabledTime.seconds
    integer    -
  classificationNode.enabledTime.time
    integer    -
  classificationNode.enabledTime.timezoneOffset
    integer    -
  classificationNode.enabledTime.year
    integer    -
  classificationNode.extAttrMap
    object    -
  classificationNode.extAttrs.[N].className
    string    类名
  classificationNode.extAttrs.[N].createTime.date
    integer    -
  classificationNode.extAttrs.[N].createTime.day
    integer    -
  classificationNode.extAttrs.[N].createTime.hours
    integer    -
  classificationNode.extAttrs.[N].createTime.minutes
    integer    -
  classificationNode.extAttrs.[N].createTime.month
    integer    -
  classificationNode.extAttrs.[N].createTime.nanos
    integer    -
  classificationNode.extAttrs.[N].createTime.seconds
    integer    -
  classificationNode.extAttrs.[N].createTime.time
    integer    -
  classificationNode.extAttrs.[N].createTime.timezoneOffset
    integer    -
  classificationNode.extAttrs.[N].createTime.year
    integer    -
  classificationNode.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.extAttrs.[N].id
    integer    ID
  classificationNode.extAttrs.[N].lastUpdateTime.date
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.day
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.hours
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.month
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.time
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  classificationNode.extAttrs.[N].lastUpdateTime.year
    integer    -
  classificationNode.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.extAttrs.[N].name
    string    名称
  classificationNode.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  classificationNode.extAttrs.[N].rdmExtensionType
    string    扩展类型
  classificationNode.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  classificationNode.extAttrs.[N].tenant.className
    string    类名
  classificationNode.extAttrs.[N].tenant.code
    string    租户编码
  classificationNode.extAttrs.[N].tenant.createTime.date
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.day
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.hours
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.minutes
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.month
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.nanos
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.seconds
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.time
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  classificationNode.extAttrs.[N].tenant.createTime.year
    integer    -
  classificationNode.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  classificationNode.extAttrs.[N].tenant.description
    string    描述
  classificationNode.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  classificationNode.extAttrs.[N].tenant.id
    integer    ID
  classificationNode.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  classificationNode.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  classificationNode.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.extAttrs.[N].tenant.name
    string    名称
  classificationNode.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  classificationNode.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  classificationNode.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  classificationNode.extAttrs.[N].tenant.securityLevel
    string    安全密级
  classificationNode.extAttrs.[N].type
    string    类型
  classificationNode.extAttrs.[N].value
    object    值
  classificationNode.fullPath
    string    用于存储当前节点全路径
  classificationNode.id
    integer    ID
  classificationNode.instantiable
    boolean    是否实例化
  classificationNode.lastUpdateTime.date
    integer    -
  classificationNode.lastUpdateTime.day
    integer    -
  classificationNode.lastUpdateTime.hours
    integer    -
  classificationNode.lastUpdateTime.minutes
    integer    -
  classificationNode.lastUpdateTime.month
    integer    -
  classificationNode.lastUpdateTime.nanos
    integer    -
  classificationNode.lastUpdateTime.seconds
    integer    -
  classificationNode.lastUpdateTime.time
    integer    -
  classificationNode.lastUpdateTime.timezoneOffset
    integer    -
  classificationNode.lastUpdateTime.year
    integer    -
  classificationNode.leafFlag
    boolean    是否叶子节点
  classificationNode.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.name
    string    中文名称
  classificationNode.nameEn
    string    NameEn
  classificationNode.parentNode.clazz
    string    类名称
  classificationNode.parentNode.id
    integer    ID
  classificationNode.rawFullPath
    string    用于存储当前节点原始全路径
  classificationNode.rdmDeleteFlag
    integer    是否删除标识
  classificationNode.rdmExtensionType
    string    扩展类型
  classificationNode.rdmVersion
    integer    系统版本，用于存储MONGO
  classificationNode.rootNode.clazz
    string    类名称
  classificationNode.rootNode.id
    integer    ID
  classificationNode.tenant.className
    string    类名
  classificationNode.tenant.code
    string    租户编码
  classificationNode.tenant.createTime.date
    integer    -
  classificationNode.tenant.createTime.day
    integer    -
  classificationNode.tenant.createTime.hours
    integer    -
  classificationNode.tenant.createTime.minutes
    integer    -
  classificationNode.tenant.createTime.month
    integer    -
  classificationNode.tenant.createTime.nanos
    integer    -
  classificationNode.tenant.createTime.seconds
    integer    -
  classificationNode.tenant.createTime.time
    integer    -
  classificationNode.tenant.createTime.timezoneOffset
    integer    -
  classificationNode.tenant.createTime.year
    integer    -
  classificationNode.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.tenant.dataSource
    string    租户使用的数据源名称
  classificationNode.tenant.description
    string    描述
  classificationNode.tenant.disableFlag
    boolean    失效标识
  classificationNode.tenant.id
    integer    ID
  classificationNode.tenant.kiaguid
    string    KIA密级
  classificationNode.tenant.lastUpdateTime.date
    integer    -
  classificationNode.tenant.lastUpdateTime.day
    integer    -
  classificationNode.tenant.lastUpdateTime.hours
    integer    -
  classificationNode.tenant.lastUpdateTime.minutes
    integer    -
  classificationNode.tenant.lastUpdateTime.month
    integer    -
  classificationNode.tenant.lastUpdateTime.nanos
    integer    -
  classificationNode.tenant.lastUpdateTime.seconds
    integer    -
  classificationNode.tenant.lastUpdateTime.time
    integer    -
  classificationNode.tenant.lastUpdateTime.timezoneOffset
    integer    -
  classificationNode.tenant.lastUpdateTime.year
    integer    -
  classificationNode.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  classificationNode.tenant.name
    string    名称
  classificationNode.tenant.rdmDeleteFlag
    integer    是否删除标识
  classificationNode.tenant.rdmExtensionType
    string    扩展类型
  classificationNode.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  classificationNode.tenant.securityLevel
    string    安全密级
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
    string    中文名称
  nameEn
    string    英文名称
  order
    integer    排序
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attributes": [
    {}
  ],
  "className": "string",
  "classificationNode": {
    "businessCode": "string",
    "className": "string",
    "classificationFlag": "string",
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
    "enable": true,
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
    "instantiable": true,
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
    }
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
  "nameEn": "string",
  "order": 0,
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
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
