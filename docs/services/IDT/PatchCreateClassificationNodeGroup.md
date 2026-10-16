# PatchCreateClassificationNodeGroup

batchCreate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/ClassificationNodeGroup/batchCreate`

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
  --params.[N].attributes.[N]
    optional    array<object>    body    属性布局列表
  --params.[N].classificationNode.clazz
    optional    string    body    类名称
  --params.[N].classificationNode.id
    optional    integer    body    ID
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
  --params.[N].id
    optional    integer    body    ID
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
    optional    string    body    中文名称
  --params.[N].nameEn
    optional    string    body    英文名称
  --params.[N].order
    optional    integer    body    排序
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT PatchCreateClassificationNodeGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchCreateClassificationNodeGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "attributes": [
          {}
        ],
        "classificationNode": {
          "clazz": "value",
          "id": 1
        },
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
        "order": 1,
        "rdmExtensionType": "value",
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
hcloud IDT PatchCreateClassificationNodeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].attributes.[N]
    array<object>    属性布局列表
  [N].className
    string    类名
  [N].classificationNode.businessCode
    string    编码
  [N].classificationNode.className
    string    类名
  [N].classificationNode.classificationFlag
    string    分类标识
  [N].classificationNode.createTime.date
    integer    -
  [N].classificationNode.createTime.day
    integer    -
  [N].classificationNode.createTime.hours
    integer    -
  [N].classificationNode.createTime.minutes
    integer    -
  [N].classificationNode.createTime.month
    integer    -
  [N].classificationNode.createTime.nanos
    integer    -
  [N].classificationNode.createTime.seconds
    integer    -
  [N].classificationNode.createTime.time
    integer    -
  [N].classificationNode.createTime.timezoneOffset
    integer    -
  [N].classificationNode.createTime.year
    integer    -
  [N].classificationNode.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.description
    string    中文描述
  [N].classificationNode.descriptionEn
    string    英文描述
  [N].classificationNode.disableFlag
    boolean    失效标识
  [N].classificationNode.disabledTime.date
    integer    -
  [N].classificationNode.disabledTime.day
    integer    -
  [N].classificationNode.disabledTime.hours
    integer    -
  [N].classificationNode.disabledTime.minutes
    integer    -
  [N].classificationNode.disabledTime.month
    integer    -
  [N].classificationNode.disabledTime.nanos
    integer    -
  [N].classificationNode.disabledTime.seconds
    integer    -
  [N].classificationNode.disabledTime.time
    integer    -
  [N].classificationNode.disabledTime.timezoneOffset
    integer    -
  [N].classificationNode.disabledTime.year
    integer    -
  [N].classificationNode.enable
    boolean    是否有效
  [N].classificationNode.enabledTime.date
    integer    -
  [N].classificationNode.enabledTime.day
    integer    -
  [N].classificationNode.enabledTime.hours
    integer    -
  [N].classificationNode.enabledTime.minutes
    integer    -
  [N].classificationNode.enabledTime.month
    integer    -
  [N].classificationNode.enabledTime.nanos
    integer    -
  [N].classificationNode.enabledTime.seconds
    integer    -
  [N].classificationNode.enabledTime.time
    integer    -
  [N].classificationNode.enabledTime.timezoneOffset
    integer    -
  [N].classificationNode.enabledTime.year
    integer    -
  [N].classificationNode.extAttrMap
    object    -
  [N].classificationNode.extAttrs.[N].className
    string    类名
  [N].classificationNode.extAttrs.[N].createTime.date
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.day
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.hours
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.minutes
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.month
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.nanos
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.seconds
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.time
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].classificationNode.extAttrs.[N].createTime.year
    integer    -
  [N].classificationNode.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.extAttrs.[N].id
    integer    ID
  [N].classificationNode.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].classificationNode.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].classificationNode.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.extAttrs.[N].name
    string    名称
  [N].classificationNode.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].classificationNode.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].classificationNode.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].classificationNode.extAttrs.[N].tenant.className
    string    类名
  [N].classificationNode.extAttrs.[N].tenant.code
    string    租户编码
  [N].classificationNode.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].classificationNode.extAttrs.[N].tenant.description
    string    描述
  [N].classificationNode.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].classificationNode.extAttrs.[N].tenant.id
    integer    ID
  [N].classificationNode.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].classificationNode.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.extAttrs.[N].tenant.name
    string    名称
  [N].classificationNode.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].classificationNode.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].classificationNode.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].classificationNode.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].classificationNode.extAttrs.[N].type
    string    类型
  [N].classificationNode.extAttrs.[N].value
    object    值
  [N].classificationNode.fullPath
    string    用于存储当前节点全路径
  [N].classificationNode.id
    integer    ID
  [N].classificationNode.instantiable
    boolean    是否实例化
  [N].classificationNode.lastUpdateTime.date
    integer    -
  [N].classificationNode.lastUpdateTime.day
    integer    -
  [N].classificationNode.lastUpdateTime.hours
    integer    -
  [N].classificationNode.lastUpdateTime.minutes
    integer    -
  [N].classificationNode.lastUpdateTime.month
    integer    -
  [N].classificationNode.lastUpdateTime.nanos
    integer    -
  [N].classificationNode.lastUpdateTime.seconds
    integer    -
  [N].classificationNode.lastUpdateTime.time
    integer    -
  [N].classificationNode.lastUpdateTime.timezoneOffset
    integer    -
  [N].classificationNode.lastUpdateTime.year
    integer    -
  [N].classificationNode.leafFlag
    boolean    是否叶子节点
  [N].classificationNode.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.name
    string    中文名称
  [N].classificationNode.nameEn
    string    NameEn
  [N].classificationNode.parentNode.clazz
    string    类名称
  [N].classificationNode.parentNode.id
    integer    ID
  [N].classificationNode.rawFullPath
    string    用于存储当前节点原始全路径
  [N].classificationNode.rdmDeleteFlag
    integer    是否删除标识
  [N].classificationNode.rdmExtensionType
    string    扩展类型
  [N].classificationNode.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].classificationNode.rootNode.clazz
    string    类名称
  [N].classificationNode.rootNode.id
    integer    ID
  [N].classificationNode.tenant.className
    string    类名
  [N].classificationNode.tenant.code
    string    租户编码
  [N].classificationNode.tenant.createTime.date
    integer    -
  [N].classificationNode.tenant.createTime.day
    integer    -
  [N].classificationNode.tenant.createTime.hours
    integer    -
  [N].classificationNode.tenant.createTime.minutes
    integer    -
  [N].classificationNode.tenant.createTime.month
    integer    -
  [N].classificationNode.tenant.createTime.nanos
    integer    -
  [N].classificationNode.tenant.createTime.seconds
    integer    -
  [N].classificationNode.tenant.createTime.time
    integer    -
  [N].classificationNode.tenant.createTime.timezoneOffset
    integer    -
  [N].classificationNode.tenant.createTime.year
    integer    -
  [N].classificationNode.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.tenant.dataSource
    string    租户使用的数据源名称
  [N].classificationNode.tenant.description
    string    描述
  [N].classificationNode.tenant.disableFlag
    boolean    失效标识
  [N].classificationNode.tenant.id
    integer    ID
  [N].classificationNode.tenant.kiaguid
    string    KIA密级
  [N].classificationNode.tenant.lastUpdateTime.date
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.day
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.hours
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.minutes
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.month
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.nanos
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.seconds
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.time
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].classificationNode.tenant.lastUpdateTime.year
    integer    -
  [N].classificationNode.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].classificationNode.tenant.name
    string    名称
  [N].classificationNode.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].classificationNode.tenant.rdmExtensionType
    string    扩展类型
  [N].classificationNode.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].classificationNode.tenant.securityLevel
    string    安全密级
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
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    中文名称
  [N].nameEn
    string    英文名称
  [N].order
    integer    排序
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
