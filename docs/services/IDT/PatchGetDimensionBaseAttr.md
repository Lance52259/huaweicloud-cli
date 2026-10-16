# PatchGetDimensionBaseAttr

batchGet

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/DimensionBaseAttr/batchGet`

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
    optional    boolean    body    是否加密，缺省值：false
  --params.ids.[N]
    optional    array<integer>    body    ID列表
```

## 请求示例

1. 执行 `hcloud IDT PatchGetDimensionBaseAttr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchGetDimensionBaseAttr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "decrypt": true,
      "ids": [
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
hcloud IDT PatchGetDimensionBaseAttr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].appAliasName
    string    维度所属应用别名
  [N].appId
    string    维度所属应用id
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
  [N].dataModelName
    string    维度模型
  [N].dataModelNumber
    string    维度模型编码
  [N].description
    string    描述
  [N].dimensionAttrId
    string    维度属性主键
  [N].dimensionAttrIdType
    string    维度属性主键类型
  [N].dimensionAttrName
    string    维度属性中文名称
  [N].dimensionAttrNameEn
    string    维度属性英文名称
  [N].dimensionAttrNameEnType
    string    维度属性英文名称类型
  [N].dimensionAttrNameType
    string    维度属性中文名称类型
  [N].dimensionAttrParentId
    string    维度属性父项ID
  [N].dimensionAttrParentIdType
    string    维度属性父项ID类型
  [N].dimensionModelDescription
    string    维度中文描述
  [N].dimensionModelDescriptionEn
    string    维度英文描述
  [N].dimensionModelName
    string    维度中文名称
  [N].dimensionModelNameEn
    string    维度英文名称
  [N].extAttrMap
    object    -
  [N].extAttrs.[N].className
    string    类名
  [N].extAttrs.[N].createTime.date
    integer    -
  [N].extAttrs.[N].createTime.day
    integer    -
  [N].extAttrs.[N].createTime.hours
    integer    -
  [N].extAttrs.[N].createTime.minutes
    integer    -
  [N].extAttrs.[N].createTime.month
    integer    -
  [N].extAttrs.[N].createTime.nanos
    integer    -
  [N].extAttrs.[N].createTime.seconds
    integer    -
  [N].extAttrs.[N].createTime.time
    integer    -
  [N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].createTime.year
    integer    -
  [N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].id
    integer    ID
  [N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].name
    string    名称
  [N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.className
    string    类名
  [N].extAttrs.[N].tenant.code
    string    租户编码
  [N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].extAttrs.[N].tenant.description
    string    描述
  [N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].extAttrs.[N].tenant.id
    integer    ID
  [N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.name
    string    名称
  [N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].extAttrs.[N].type
    string    类型
  [N].extAttrs.[N].value
    object    值
  [N].id
    integer    ID
  [N].innerCode
    string    innerCode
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "appAliasName": "string",
    "appId": "string",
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
    "dataModelName": "string",
    "dataModelNumber": "string",
    "description": "string",
    "dimensionAttrId": "string",
    "dimensionAttrIdType": "string",
    "dimensionAttrName": "string",
    "dimensionAttrNameEn": "string",
    "dimensionAttrNameEnType": "string",
    "dimensionAttrNameType": "string",
    "dimensionAttrParentId": "string",
    "dimensionAttrParentIdType": "string",
    "dimensionModelDescription": "string",
    "dimensionModelDescriptionEn": "string",
    "dimensionModelName": "string",
    "dimensionModelNameEn": "string",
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
    "innerCode": "string",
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
