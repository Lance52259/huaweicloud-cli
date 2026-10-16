# ListHistorycustomservice

通过主对象ID获取所有版本对象列表

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/customservice/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --masterId
    required    integer    query    masterId
```

## 请求示例

```bash
hcloud IDT ListHistorycustomservice --cli-profile=profileName --appName=value --masterId=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].apiCenterInfo.abnormalResponseExample
    string    异常响应示例
  [N].apiCenterInfo.apiCenterNumber
    string    API Center 编码
  [N].apiCenterInfo.apiDescription
    string    中文描述
  [N].apiCenterInfo.apiDescriptionEn
    string    英文描述
  [N].apiCenterInfo.apiName
    string    中文名称
  [N].apiCenterInfo.apiNameEn
    string    英文名称
  [N].apiCenterInfo.apiURL
    string    API URL
  [N].apiCenterInfo.className
    string    类名
  [N].apiCenterInfo.createTime.date
    integer    -
  [N].apiCenterInfo.createTime.day
    integer    -
  [N].apiCenterInfo.createTime.hours
    integer    -
  [N].apiCenterInfo.createTime.minutes
    integer    -
  [N].apiCenterInfo.createTime.month
    integer    -
  [N].apiCenterInfo.createTime.nanos
    integer    -
  [N].apiCenterInfo.createTime.seconds
    integer    -
  [N].apiCenterInfo.createTime.time
    integer    -
  [N].apiCenterInfo.createTime.timezoneOffset
    integer    -
  [N].apiCenterInfo.createTime.year
    integer    -
  [N].apiCenterInfo.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].apiCenterInfo.errorCodeDefine
    string    错误码定义（列表）
  [N].apiCenterInfo.id
    integer    ID
  [N].apiCenterInfo.lastUpdateTime.date
    integer    -
  [N].apiCenterInfo.lastUpdateTime.day
    integer    -
  [N].apiCenterInfo.lastUpdateTime.hours
    integer    -
  [N].apiCenterInfo.lastUpdateTime.minutes
    integer    -
  [N].apiCenterInfo.lastUpdateTime.month
    integer    -
  [N].apiCenterInfo.lastUpdateTime.nanos
    integer    -
  [N].apiCenterInfo.lastUpdateTime.seconds
    integer    -
  [N].apiCenterInfo.lastUpdateTime.time
    integer    -
  [N].apiCenterInfo.lastUpdateTime.timezoneOffset
    integer    -
  [N].apiCenterInfo.lastUpdateTime.year
    integer    -
  [N].apiCenterInfo.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].apiCenterInfo.normalResponseExample
    string    正常响应示例
  [N].apiCenterInfo.rdmDeleteFlag
    integer    是否删除标识
  [N].apiCenterInfo.rdmExtensionType
    string    扩展类型
  [N].apiCenterInfo.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].apiCenterInfo.realUrl
    string    realUrl
  [N].apiCenterInfo.requestDefine
    string    请求参数的定义
  [N].apiCenterInfo.requestExample
    string    请求示例
  [N].apiCenterInfo.requestMethod
    string    请求类型
  [N].apiCenterInfo.responseDefine
    string    响应参数的定义
  [N].apiCenterInfo.tenant.className
    string    类名
  [N].apiCenterInfo.tenant.code
    string    租户编码
  [N].apiCenterInfo.tenant.createTime.date
    integer    -
  [N].apiCenterInfo.tenant.createTime.day
    integer    -
  [N].apiCenterInfo.tenant.createTime.hours
    integer    -
  [N].apiCenterInfo.tenant.createTime.minutes
    integer    -
  [N].apiCenterInfo.tenant.createTime.month
    integer    -
  [N].apiCenterInfo.tenant.createTime.nanos
    integer    -
  [N].apiCenterInfo.tenant.createTime.seconds
    integer    -
  [N].apiCenterInfo.tenant.createTime.time
    integer    -
  [N].apiCenterInfo.tenant.createTime.timezoneOffset
    integer    -
  [N].apiCenterInfo.tenant.createTime.year
    integer    -
  [N].apiCenterInfo.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].apiCenterInfo.tenant.dataSource
    string    租户使用的数据源名称
  [N].apiCenterInfo.tenant.description
    string    描述
  [N].apiCenterInfo.tenant.disableFlag
    boolean    失效标识
  [N].apiCenterInfo.tenant.id
    integer    ID
  [N].apiCenterInfo.tenant.kiaguid
    string    KIA密级
  [N].apiCenterInfo.tenant.lastUpdateTime.date
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.day
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.hours
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.minutes
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.month
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.nanos
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.seconds
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.time
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].apiCenterInfo.tenant.lastUpdateTime.year
    integer    -
  [N].apiCenterInfo.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].apiCenterInfo.tenant.name
    string    名称
  [N].apiCenterInfo.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].apiCenterInfo.tenant.rdmExtensionType
    string    扩展类型
  [N].apiCenterInfo.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].apiCenterInfo.tenant.securityLevel
    string    安全密级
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
  [N].disabled
    boolean    是否失效
  [N].gray
    boolean    是否灰度数据
  [N].id
    integer    ID
  [N].iteration
    integer    迭代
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
  [N].latest
    boolean    数据是否可用
  [N].master.apiNumber
    string    API编码
  [N].master.apiType
    string    API类型，目前仅支持JAVA,JAVASCRIPT
  [N].master.className
    string    类名
  [N].master.createTime.date
    integer    -
  [N].master.createTime.day
    integer    -
  [N].master.createTime.hours
    integer    -
  [N].master.createTime.minutes
    integer    -
  [N].master.createTime.month
    integer    -
  [N].master.createTime.nanos
    integer    -
  [N].master.createTime.seconds
    integer    -
  [N].master.createTime.time
    integer    -
  [N].master.createTime.timezoneOffset
    integer    -
  [N].master.createTime.year
    integer    -
  [N].master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.id
    integer    ID
  [N].master.lastUpdateTime.date
    integer    -
  [N].master.lastUpdateTime.day
    integer    -
  [N].master.lastUpdateTime.hours
    integer    -
  [N].master.lastUpdateTime.minutes
    integer    -
  [N].master.lastUpdateTime.month
    integer    -
  [N].master.lastUpdateTime.nanos
    integer    -
  [N].master.lastUpdateTime.seconds
    integer    -
  [N].master.lastUpdateTime.time
    integer    -
  [N].master.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.lastUpdateTime.year
    integer    -
  [N].master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.rdmDeleteFlag
    integer    是否删除标识
  [N].master.rdmExtensionType
    string    扩展类型
  [N].master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tagList.[N].className
    string    类名
  [N].master.tagList.[N].createTime.date
    integer    -
  [N].master.tagList.[N].createTime.day
    integer    -
  [N].master.tagList.[N].createTime.hours
    integer    -
  [N].master.tagList.[N].createTime.minutes
    integer    -
  [N].master.tagList.[N].createTime.month
    integer    -
  [N].master.tagList.[N].createTime.nanos
    integer    -
  [N].master.tagList.[N].createTime.seconds
    integer    -
  [N].master.tagList.[N].createTime.time
    integer    -
  [N].master.tagList.[N].createTime.timezoneOffset
    integer    -
  [N].master.tagList.[N].createTime.year
    integer    -
  [N].master.tagList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tagList.[N].id
    integer    ID
  [N].master.tagList.[N].lastUpdateTime.date
    integer    -
  [N].master.tagList.[N].lastUpdateTime.day
    integer    -
  [N].master.tagList.[N].lastUpdateTime.hours
    integer    -
  [N].master.tagList.[N].lastUpdateTime.minutes
    integer    -
  [N].master.tagList.[N].lastUpdateTime.month
    integer    -
  [N].master.tagList.[N].lastUpdateTime.nanos
    integer    -
  [N].master.tagList.[N].lastUpdateTime.seconds
    integer    -
  [N].master.tagList.[N].lastUpdateTime.time
    integer    -
  [N].master.tagList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].master.tagList.[N].lastUpdateTime.year
    integer    -
  [N].master.tagList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tagList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].master.tagList.[N].rdmExtensionType
    string    扩展类型
  [N].master.tagList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tagList.[N].tenant.className
    string    类名
  [N].master.tagList.[N].tenant.code
    string    租户编码
  [N].master.tagList.[N].tenant.createTime.date
    integer    -
  [N].master.tagList.[N].tenant.createTime.day
    integer    -
  [N].master.tagList.[N].tenant.createTime.hours
    integer    -
  [N].master.tagList.[N].tenant.createTime.minutes
    integer    -
  [N].master.tagList.[N].tenant.createTime.month
    integer    -
  [N].master.tagList.[N].tenant.createTime.nanos
    integer    -
  [N].master.tagList.[N].tenant.createTime.seconds
    integer    -
  [N].master.tagList.[N].tenant.createTime.time
    integer    -
  [N].master.tagList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].master.tagList.[N].tenant.createTime.year
    integer    -
  [N].master.tagList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tagList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].master.tagList.[N].tenant.description
    string    描述
  [N].master.tagList.[N].tenant.disableFlag
    boolean    失效标识
  [N].master.tagList.[N].tenant.id
    integer    ID
  [N].master.tagList.[N].tenant.kiaguid
    string    KIA密级
  [N].master.tagList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.tagList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].master.tagList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tagList.[N].tenant.name
    string    名称
  [N].master.tagList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].master.tagList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].master.tagList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tagList.[N].tenant.securityLevel
    string    安全密级
  [N].master.tenant.className
    string    类名
  [N].master.tenant.code
    string    租户编码
  [N].master.tenant.createTime.date
    integer    -
  [N].master.tenant.createTime.day
    integer    -
  [N].master.tenant.createTime.hours
    integer    -
  [N].master.tenant.createTime.minutes
    integer    -
  [N].master.tenant.createTime.month
    integer    -
  [N].master.tenant.createTime.nanos
    integer    -
  [N].master.tenant.createTime.seconds
    integer    -
  [N].master.tenant.createTime.time
    integer    -
  [N].master.tenant.createTime.timezoneOffset
    integer    -
  [N].master.tenant.createTime.year
    integer    -
  [N].master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tenant.dataSource
    string    租户使用的数据源名称
  [N].master.tenant.description
    string    描述
  [N].master.tenant.disableFlag
    boolean    失效标识
  [N].master.tenant.id
    integer    ID
  [N].master.tenant.kiaguid
    string    KIA密级
  [N].master.tenant.lastUpdateTime.date
    integer    -
  [N].master.tenant.lastUpdateTime.day
    integer    -
  [N].master.tenant.lastUpdateTime.hours
    integer    -
  [N].master.tenant.lastUpdateTime.minutes
    integer    -
  [N].master.tenant.lastUpdateTime.month
    integer    -
  [N].master.tenant.lastUpdateTime.nanos
    integer    -
  [N].master.tenant.lastUpdateTime.seconds
    integer    -
  [N].master.tenant.lastUpdateTime.time
    integer    -
  [N].master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.tenant.lastUpdateTime.year
    integer    -
  [N].master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tenant.name
    string    名称
  [N].master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].master.tenant.rdmExtensionType
    string    扩展类型
  [N].master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tenant.securityLevel
    string    安全密级
  [N].master.tenantAppId
    string    租户APPID
  [N].master.tenantNameEn
    string    租户名称
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].needAccessControlled
    boolean    是否需要鉴权控制
  [N].needPublishToApiCenter
    boolean    是否发布API
  [N].owner
    string    责任人
  [N].publishedToApiCenter
    boolean    是否已经发布至API
  [N].publishedToApiCenterTime.date
    integer    -
  [N].publishedToApiCenterTime.day
    integer    -
  [N].publishedToApiCenterTime.hours
    integer    -
  [N].publishedToApiCenterTime.minutes
    integer    -
  [N].publishedToApiCenterTime.month
    integer    -
  [N].publishedToApiCenterTime.nanos
    integer    -
  [N].publishedToApiCenterTime.seconds
    integer    -
  [N].publishedToApiCenterTime.time
    integer    -
  [N].publishedToApiCenterTime.timezoneOffset
    integer    -
  [N].publishedToApiCenterTime.year
    integer    -
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].requestClass
    string    入参类定义
  [N].responseClass
    string    出参类定义
  [N].securityLevel
    string    安全密级
  [N].serviceClass
    string    服务类定义
  [N].state
    string    生命周期状态
  [N].supportPagination
    boolean    是否支持分页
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
  [N].version
    string    版本
  [N].workingCopy
    boolean    检出版本标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
