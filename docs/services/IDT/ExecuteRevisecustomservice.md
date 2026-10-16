# ExecuteRevisecustomservice

服务对象修订

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/customservice/revise`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --versionId
    required    integer    query    versionId
```

## 请求示例

```bash
hcloud IDT ExecuteRevisecustomservice --cli-profile=profileName --appName=value --versionId=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiCenterInfo.abnormalResponseExample
    string    异常响应示例
  apiCenterInfo.apiCenterNumber
    string    API Center 编码
  apiCenterInfo.apiDescription
    string    中文描述
  apiCenterInfo.apiDescriptionEn
    string    英文描述
  apiCenterInfo.apiName
    string    中文名称
  apiCenterInfo.apiNameEn
    string    英文名称
  apiCenterInfo.apiURL
    string    API URL
  apiCenterInfo.className
    string    类名
  apiCenterInfo.createTime.date
    integer    -
  apiCenterInfo.createTime.day
    integer    -
  apiCenterInfo.createTime.hours
    integer    -
  apiCenterInfo.createTime.minutes
    integer    -
  apiCenterInfo.createTime.month
    integer    -
  apiCenterInfo.createTime.nanos
    integer    -
  apiCenterInfo.createTime.seconds
    integer    -
  apiCenterInfo.createTime.time
    integer    -
  apiCenterInfo.createTime.timezoneOffset
    integer    -
  apiCenterInfo.createTime.year
    integer    -
  apiCenterInfo.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  apiCenterInfo.errorCodeDefine
    string    错误码定义（列表）
  apiCenterInfo.id
    integer    ID
  apiCenterInfo.lastUpdateTime.date
    integer    -
  apiCenterInfo.lastUpdateTime.day
    integer    -
  apiCenterInfo.lastUpdateTime.hours
    integer    -
  apiCenterInfo.lastUpdateTime.minutes
    integer    -
  apiCenterInfo.lastUpdateTime.month
    integer    -
  apiCenterInfo.lastUpdateTime.nanos
    integer    -
  apiCenterInfo.lastUpdateTime.seconds
    integer    -
  apiCenterInfo.lastUpdateTime.time
    integer    -
  apiCenterInfo.lastUpdateTime.timezoneOffset
    integer    -
  apiCenterInfo.lastUpdateTime.year
    integer    -
  apiCenterInfo.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  apiCenterInfo.normalResponseExample
    string    正常响应示例
  apiCenterInfo.rdmDeleteFlag
    integer    是否删除标识
  apiCenterInfo.rdmExtensionType
    string    扩展类型
  apiCenterInfo.rdmVersion
    integer    系统版本，用于存储MONGO
  apiCenterInfo.realUrl
    string    realUrl
  apiCenterInfo.requestDefine
    string    请求参数的定义
  apiCenterInfo.requestExample
    string    请求示例
  apiCenterInfo.requestMethod
    string    请求类型
  apiCenterInfo.responseDefine
    string    响应参数的定义
  apiCenterInfo.tenant.className
    string    类名
  apiCenterInfo.tenant.code
    string    租户编码
  apiCenterInfo.tenant.createTime.date
    integer    -
  apiCenterInfo.tenant.createTime.day
    integer    -
  apiCenterInfo.tenant.createTime.hours
    integer    -
  apiCenterInfo.tenant.createTime.minutes
    integer    -
  apiCenterInfo.tenant.createTime.month
    integer    -
  apiCenterInfo.tenant.createTime.nanos
    integer    -
  apiCenterInfo.tenant.createTime.seconds
    integer    -
  apiCenterInfo.tenant.createTime.time
    integer    -
  apiCenterInfo.tenant.createTime.timezoneOffset
    integer    -
  apiCenterInfo.tenant.createTime.year
    integer    -
  apiCenterInfo.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  apiCenterInfo.tenant.dataSource
    string    租户使用的数据源名称
  apiCenterInfo.tenant.description
    string    描述
  apiCenterInfo.tenant.disableFlag
    boolean    失效标识
  apiCenterInfo.tenant.id
    integer    ID
  apiCenterInfo.tenant.kiaguid
    string    KIA密级
  apiCenterInfo.tenant.lastUpdateTime.date
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.day
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.hours
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.minutes
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.month
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.nanos
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.seconds
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.time
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.timezoneOffset
    integer    -
  apiCenterInfo.tenant.lastUpdateTime.year
    integer    -
  apiCenterInfo.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  apiCenterInfo.tenant.name
    string    名称
  apiCenterInfo.tenant.rdmDeleteFlag
    integer    是否删除标识
  apiCenterInfo.tenant.rdmExtensionType
    string    扩展类型
  apiCenterInfo.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  apiCenterInfo.tenant.securityLevel
    string    安全密级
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
  disabled
    boolean    是否失效
  gray
    boolean    是否灰度数据
  id
    integer    ID
  iteration
    integer    迭代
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
  latest
    boolean    数据是否可用
  master.apiNumber
    string    API编码
  master.apiType
    string    API类型，目前仅支持JAVA,JAVASCRIPT
  master.className
    string    类名
  master.createTime.date
    integer    -
  master.createTime.day
    integer    -
  master.createTime.hours
    integer    -
  master.createTime.minutes
    integer    -
  master.createTime.month
    integer    -
  master.createTime.nanos
    integer    -
  master.createTime.seconds
    integer    -
  master.createTime.time
    integer    -
  master.createTime.timezoneOffset
    integer    -
  master.createTime.year
    integer    -
  master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  master.id
    integer    ID
  master.lastUpdateTime.date
    integer    -
  master.lastUpdateTime.day
    integer    -
  master.lastUpdateTime.hours
    integer    -
  master.lastUpdateTime.minutes
    integer    -
  master.lastUpdateTime.month
    integer    -
  master.lastUpdateTime.nanos
    integer    -
  master.lastUpdateTime.seconds
    integer    -
  master.lastUpdateTime.time
    integer    -
  master.lastUpdateTime.timezoneOffset
    integer    -
  master.lastUpdateTime.year
    integer    -
  master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  master.rdmDeleteFlag
    integer    是否删除标识
  master.rdmExtensionType
    string    扩展类型
  master.rdmVersion
    integer    系统版本，用于存储MONGO
  master.tagList.[N].className
    string    类名
  master.tagList.[N].createTime.date
    integer    -
  master.tagList.[N].createTime.day
    integer    -
  master.tagList.[N].createTime.hours
    integer    -
  master.tagList.[N].createTime.minutes
    integer    -
  master.tagList.[N].createTime.month
    integer    -
  master.tagList.[N].createTime.nanos
    integer    -
  master.tagList.[N].createTime.seconds
    integer    -
  master.tagList.[N].createTime.time
    integer    -
  master.tagList.[N].createTime.timezoneOffset
    integer    -
  master.tagList.[N].createTime.year
    integer    -
  master.tagList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  master.tagList.[N].id
    integer    ID
  master.tagList.[N].lastUpdateTime.date
    integer    -
  master.tagList.[N].lastUpdateTime.day
    integer    -
  master.tagList.[N].lastUpdateTime.hours
    integer    -
  master.tagList.[N].lastUpdateTime.minutes
    integer    -
  master.tagList.[N].lastUpdateTime.month
    integer    -
  master.tagList.[N].lastUpdateTime.nanos
    integer    -
  master.tagList.[N].lastUpdateTime.seconds
    integer    -
  master.tagList.[N].lastUpdateTime.time
    integer    -
  master.tagList.[N].lastUpdateTime.timezoneOffset
    integer    -
  master.tagList.[N].lastUpdateTime.year
    integer    -
  master.tagList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  master.tagList.[N].rdmDeleteFlag
    integer    是否删除标识
  master.tagList.[N].rdmExtensionType
    string    扩展类型
  master.tagList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  master.tagList.[N].tenant.className
    string    类名
  master.tagList.[N].tenant.code
    string    租户编码
  master.tagList.[N].tenant.createTime.date
    integer    -
  master.tagList.[N].tenant.createTime.day
    integer    -
  master.tagList.[N].tenant.createTime.hours
    integer    -
  master.tagList.[N].tenant.createTime.minutes
    integer    -
  master.tagList.[N].tenant.createTime.month
    integer    -
  master.tagList.[N].tenant.createTime.nanos
    integer    -
  master.tagList.[N].tenant.createTime.seconds
    integer    -
  master.tagList.[N].tenant.createTime.time
    integer    -
  master.tagList.[N].tenant.createTime.timezoneOffset
    integer    -
  master.tagList.[N].tenant.createTime.year
    integer    -
  master.tagList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  master.tagList.[N].tenant.dataSource
    string    租户使用的数据源名称
  master.tagList.[N].tenant.description
    string    描述
  master.tagList.[N].tenant.disableFlag
    boolean    失效标识
  master.tagList.[N].tenant.id
    integer    ID
  master.tagList.[N].tenant.kiaguid
    string    KIA密级
  master.tagList.[N].tenant.lastUpdateTime.date
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.day
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.hours
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.minutes
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.month
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.nanos
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.seconds
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.time
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  master.tagList.[N].tenant.lastUpdateTime.year
    integer    -
  master.tagList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  master.tagList.[N].tenant.name
    string    名称
  master.tagList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  master.tagList.[N].tenant.rdmExtensionType
    string    扩展类型
  master.tagList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  master.tagList.[N].tenant.securityLevel
    string    安全密级
  master.tenant.className
    string    类名
  master.tenant.code
    string    租户编码
  master.tenant.createTime.date
    integer    -
  master.tenant.createTime.day
    integer    -
  master.tenant.createTime.hours
    integer    -
  master.tenant.createTime.minutes
    integer    -
  master.tenant.createTime.month
    integer    -
  master.tenant.createTime.nanos
    integer    -
  master.tenant.createTime.seconds
    integer    -
  master.tenant.createTime.time
    integer    -
  master.tenant.createTime.timezoneOffset
    integer    -
  master.tenant.createTime.year
    integer    -
  master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  master.tenant.dataSource
    string    租户使用的数据源名称
  master.tenant.description
    string    描述
  master.tenant.disableFlag
    boolean    失效标识
  master.tenant.id
    integer    ID
  master.tenant.kiaguid
    string    KIA密级
  master.tenant.lastUpdateTime.date
    integer    -
  master.tenant.lastUpdateTime.day
    integer    -
  master.tenant.lastUpdateTime.hours
    integer    -
  master.tenant.lastUpdateTime.minutes
    integer    -
  master.tenant.lastUpdateTime.month
    integer    -
  master.tenant.lastUpdateTime.nanos
    integer    -
  master.tenant.lastUpdateTime.seconds
    integer    -
  master.tenant.lastUpdateTime.time
    integer    -
  master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  master.tenant.lastUpdateTime.year
    integer    -
  master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  master.tenant.name
    string    名称
  master.tenant.rdmDeleteFlag
    integer    是否删除标识
  master.tenant.rdmExtensionType
    string    扩展类型
  master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  master.tenant.securityLevel
    string    安全密级
  master.tenantAppId
    string    租户APPID
  master.tenantNameEn
    string    租户名称
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameEn
    string    英文名称
  needAccessControlled
    boolean    是否需要鉴权控制
  needPublishToApiCenter
    boolean    是否发布API
  owner
    string    责任人
  publishedToApiCenter
    boolean    是否已经发布至API
  publishedToApiCenterTime.date
    integer    -
  publishedToApiCenterTime.day
    integer    -
  publishedToApiCenterTime.hours
    integer    -
  publishedToApiCenterTime.minutes
    integer    -
  publishedToApiCenterTime.month
    integer    -
  publishedToApiCenterTime.nanos
    integer    -
  publishedToApiCenterTime.seconds
    integer    -
  publishedToApiCenterTime.time
    integer    -
  publishedToApiCenterTime.timezoneOffset
    integer    -
  publishedToApiCenterTime.year
    integer    -
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  requestClass
    string    入参类定义
  responseClass
    string    出参类定义
  securityLevel
    string    安全密级
  serviceClass
    string    服务类定义
  state
    string    生命周期状态
  supportPagination
    boolean    是否支持分页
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
  version
    string    版本
  workingCopy
    boolean    检出版本标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiCenterInfo": {
    "abnormalResponseExample": "string",
    "apiCenterNumber": "string",
    "apiDescription": "string",
    "apiDescriptionEn": "string",
    "apiName": "string",
    "apiNameEn": "string",
    "apiURL": "string",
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
    "errorCodeDefine": "string",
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
    "normalResponseExample": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "realUrl": "string",
    "requestDefine": "string",
    "requestExample": "string",
    "requestMethod": "string",
    "responseDefine": "string",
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
  "disabled": true,
  "gray": true,
  "id": 0,
  "iteration": 0,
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
  "latest": true,
  "master": {
    "apiNumber": "string",
    "apiType": "string",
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
    "tagList": [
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
    ],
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
    "tenantAppId": "string",
    "tenantNameEn": "string"
  },
  "modifier": "string",
  "name": "string",
  "nameEn": "string",
  "needAccessControlled": true,
  "needPublishToApiCenter": true,
  "owner": "string",
  "publishedToApiCenter": true,
  "publishedToApiCenterTime": {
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
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "requestClass": "string",
  "responseClass": "string",
  "securityLevel": "string",
  "serviceClass": "string",
  "state": "string",
  "supportPagination": true,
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
  "version": "string",
  "workingCopy": true
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
