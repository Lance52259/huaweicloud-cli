# CheckoutAndUpdateXdmSearchServDefine

checkoutAndUpdate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServDefine/checkoutAndUpdate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.creator
    optional    string    body    创建人
  --params.customLinkSet.[N]
    optional    array<string>    body    关系实体名称集合，与workCopyType的值CUSTOM配合使用
  --params.data.branch.createTime.date
    optional    integer    body    -
  --params.data.branch.createTime.hours
    optional    integer    body    -
  --params.data.branch.createTime.minutes
    optional    integer    body    -
  --params.data.branch.createTime.month
    optional    integer    body    -
  --params.data.branch.createTime.nanos
    optional    integer    body    -
  --params.data.branch.createTime.seconds
    optional    integer    body    -
  --params.data.branch.createTime.time
    optional    integer    body    -
  --params.data.branch.createTime.year
    optional    integer    body    -
  --params.data.branch.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.branch.id
    optional    integer    body    ID
  --params.data.branch.lastUpdateTime.date
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.hours
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.month
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.time
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.year
    optional    integer    body    -
  --params.data.branch.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.branch.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.branch.rdmExtensionType
    optional    string    body    扩展类型
  --params.data.checkOutTime.date
    optional    integer    body    -
  --params.data.checkOutTime.hours
    optional    integer    body    -
  --params.data.checkOutTime.minutes
    optional    integer    body    -
  --params.data.checkOutTime.month
    optional    integer    body    -
  --params.data.checkOutTime.nanos
    optional    integer    body    -
  --params.data.checkOutTime.seconds
    optional    integer    body    -
  --params.data.checkOutTime.time
    optional    integer    body    -
  --params.data.checkOutTime.year
    optional    integer    body    -
  --params.data.checkOutUserName
    optional    string    body    检出用户名称
  --params.data.createTime.date
    optional    integer    body    -
  --params.data.createTime.hours
    optional    integer    body    -
  --params.data.createTime.minutes
    optional    integer    body    -
  --params.data.createTime.month
    optional    integer    body    -
  --params.data.createTime.nanos
    optional    integer    body    -
  --params.data.createTime.seconds
    optional    integer    body    -
  --params.data.createTime.time
    optional    integer    body    -
  --params.data.createTime.year
    optional    integer    body    -
  --params.data.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.description
    optional    string    body    描述
  --params.data.descriptionEn
    optional    string    body    英文描述
  --params.data.disableFlag
    optional    boolean    body    失效标识
  --params.data.dmentityVersion
    optional    string    body    对应typedefinition中的entityversion
  --params.data.dmentityVersionName
    optional    string    body    实体名称
  --params.data.esindexId
    optional    string    body    es索引id，配置灵犀搜索后返回的索引id
  --params.data.graphId
    optional    string    body    关联图id
  --params.data.id
    optional    integer    body    ID
  --params.data.kiaguid
    optional    string    body    关键信息资产ID
  --params.data.lastUpdateTime.date
    optional    integer    body    -
  --params.data.lastUpdateTime.hours
    optional    integer    body    -
  --params.data.lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.lastUpdateTime.month
    optional    integer    body    -
  --params.data.lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.lastUpdateTime.time
    optional    integer    body    -
  --params.data.lastUpdateTime.year
    optional    integer    body    -
  --params.data.lifecycleState.clazz
    optional    string    body    类名称
  --params.data.lifecycleState.id
    optional    integer    body    ID
  --params.data.master.createTime.date
    optional    integer    body    -
  --params.data.master.createTime.hours
    optional    integer    body    -
  --params.data.master.createTime.minutes
    optional    integer    body    -
  --params.data.master.createTime.month
    optional    integer    body    -
  --params.data.master.createTime.nanos
    optional    integer    body    -
  --params.data.master.createTime.seconds
    optional    integer    body    -
  --params.data.master.createTime.time
    optional    integer    body    -
  --params.data.master.createTime.year
    optional    integer    body    -
  --params.data.master.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.master.id
    optional    integer    body    ID
  --params.data.master.lastUpdateTime.date
    optional    integer    body    -
  --params.data.master.lastUpdateTime.hours
    optional    integer    body    -
  --params.data.master.lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.master.lastUpdateTime.month
    optional    integer    body    -
  --params.data.master.lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.master.lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.master.lastUpdateTime.time
    optional    integer    body    -
  --params.data.master.lastUpdateTime.year
    optional    integer    body    -
  --params.data.master.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.master.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.master.rdmExtensionType
    optional    string    body    扩展类型
  --params.data.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.name
    optional    string    body    名称
  --params.data.nameEn
    optional    string    body    英文名称
  --params.data.needRefresh
    optional    boolean    body    是否需要更新
  --params.data.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.owner
    optional    string    body    服务拥有者
  --params.data.rdmExtensionType
    optional    string    body    扩展类型
  --params.data.securityLevel
    optional    string    body    安全级别
  --params.data.step
    optional    integer    body    链路的第几步
  --params.lifecycleState.clazz
    optional    string    body    类名称
  --params.lifecycleState.id
    optional    integer    body    ID
  --params.lifecycleTemplate.clazz
    optional    string    body    类名称
  --params.lifecycleTemplate.id
    optional    integer    body    ID
  --params.masterId
    optional    integer    body    小版本ID
  --params.modifier
    optional    string    body    更新人
  --params.workCopyType
    optional    string    body    关系COPY类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT CheckoutAndUpdateXdmSearchServDefine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CheckoutAndUpdateXdmSearchServDefine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "creator": "string",
      "customLinkSet": [
        {}
      ],
      "data": {
        "branch": {
          "createTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "creator": "string",
          "id": 0,
          "lastUpdateTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "modifier": "string",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "string"
        },
        "checkOutTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "checkOutUserName": "string",
        "createTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "creator": "string",
        "description": "string",
        "descriptionEn": "string",
        "disableFlag": false,
        "dmentityVersion": "string",
        "dmentityVersionName": "string",
        "esindexId": "string",
        "graphId": "string",
        "id": 0,
        "kiaguid": "string",
        "lastUpdateTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "lifecycleState": {
          "clazz": "string",
          "id": 0
        },
        "master": {
          "createTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "creator": "string",
          "id": 0,
          "lastUpdateTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "modifier": "string",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "string"
        },
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needRefresh": false,
        "needSetNullAttrs": [
          {}
        ],
        "owner": "string",
        "rdmExtensionType": "string",
        "securityLevel": "string",
        "step": 0
      },
      "lifecycleState": {
        "clazz": "string",
        "id": 0
      },
      "lifecycleTemplate": {
        "clazz": "string",
        "id": 0
      },
      "masterId": 0,
      "modifier": "string",
      "workCopyType": "BOTH"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT CheckoutAndUpdateXdmSearchServDefine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  branch.className
    string    类名
  branch.createTime.date
    integer    -
  branch.createTime.day
    integer    -
  branch.createTime.hours
    integer    -
  branch.createTime.minutes
    integer    -
  branch.createTime.month
    integer    -
  branch.createTime.nanos
    integer    -
  branch.createTime.seconds
    integer    -
  branch.createTime.time
    integer    -
  branch.createTime.timezoneOffset
    integer    -
  branch.createTime.year
    integer    -
  branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  branch.id
    integer    ID
  branch.lastUpdateTime.date
    integer    -
  branch.lastUpdateTime.day
    integer    -
  branch.lastUpdateTime.hours
    integer    -
  branch.lastUpdateTime.minutes
    integer    -
  branch.lastUpdateTime.month
    integer    -
  branch.lastUpdateTime.nanos
    integer    -
  branch.lastUpdateTime.seconds
    integer    -
  branch.lastUpdateTime.time
    integer    -
  branch.lastUpdateTime.timezoneOffset
    integer    -
  branch.lastUpdateTime.year
    integer    -
  branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  branch.rdmDeleteFlag
    integer    是否删除标识
  branch.rdmExtensionType
    string    扩展类型
  branch.rdmVersion
    integer    系统版本，用于存储MONGO
  branch.tenant.className
    string    类名
  branch.tenant.code
    string    租户编码
  branch.tenant.createTime.date
    integer    -
  branch.tenant.createTime.day
    integer    -
  branch.tenant.createTime.hours
    integer    -
  branch.tenant.createTime.minutes
    integer    -
  branch.tenant.createTime.month
    integer    -
  branch.tenant.createTime.nanos
    integer    -
  branch.tenant.createTime.seconds
    integer    -
  branch.tenant.createTime.time
    integer    -
  branch.tenant.createTime.timezoneOffset
    integer    -
  branch.tenant.createTime.year
    integer    -
  branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  branch.tenant.dataSource
    string    租户使用的数据源名称
  branch.tenant.description
    string    描述
  branch.tenant.disableFlag
    boolean    失效标识
  branch.tenant.id
    integer    ID
  branch.tenant.kiaguid
    string    KIA密级
  branch.tenant.lastUpdateTime.date
    integer    -
  branch.tenant.lastUpdateTime.day
    integer    -
  branch.tenant.lastUpdateTime.hours
    integer    -
  branch.tenant.lastUpdateTime.minutes
    integer    -
  branch.tenant.lastUpdateTime.month
    integer    -
  branch.tenant.lastUpdateTime.nanos
    integer    -
  branch.tenant.lastUpdateTime.seconds
    integer    -
  branch.tenant.lastUpdateTime.time
    integer    -
  branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  branch.tenant.lastUpdateTime.year
    integer    -
  branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  branch.tenant.name
    string    名称
  branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  branch.tenant.rdmExtensionType
    string    扩展类型
  branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  branch.tenant.securityLevel
    string    安全密级
  branch.version
    string    大版本号
  checkOutTime.date
    integer    -
  checkOutTime.day
    integer    -
  checkOutTime.hours
    integer    -
  checkOutTime.minutes
    integer    -
  checkOutTime.month
    integer    -
  checkOutTime.nanos
    integer    -
  checkOutTime.seconds
    integer    -
  checkOutTime.time
    integer    -
  checkOutTime.timezoneOffset
    integer    -
  checkOutTime.year
    integer    -
  checkOutUserName
    string    检出人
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
  dmentityVersion
    string    对应typedefinition中的entityversion
  dmentityVersionName
    string    实体名称
  esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  graphId
    string    关联图id
  id
    integer    ID
  iteration
    integer    迭代版本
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
    boolean    最新有效
  latestIteration
    boolean    最新迭代
  latestVersion
    boolean    最新版本
  lifecycleState.businessCode
    string    编码
  lifecycleState.className
    string    类名
  lifecycleState.createTime.date
    integer    -
  lifecycleState.createTime.day
    integer    -
  lifecycleState.createTime.hours
    integer    -
  lifecycleState.createTime.minutes
    integer    -
  lifecycleState.createTime.month
    integer    -
  lifecycleState.createTime.nanos
    integer    -
  lifecycleState.createTime.seconds
    integer    -
  lifecycleState.createTime.time
    integer    -
  lifecycleState.createTime.timezoneOffset
    integer    -
  lifecycleState.createTime.year
    integer    -
  lifecycleState.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.description
    string    中文描述
  lifecycleState.descriptionEn
    string    英文描述
  lifecycleState.disableFlag
    boolean    失效标识
  lifecycleState.extAttrMap
    object    -
  lifecycleState.extAttrs.[N].className
    string    类名
  lifecycleState.extAttrs.[N].createTime.date
    integer    -
  lifecycleState.extAttrs.[N].createTime.day
    integer    -
  lifecycleState.extAttrs.[N].createTime.hours
    integer    -
  lifecycleState.extAttrs.[N].createTime.minutes
    integer    -
  lifecycleState.extAttrs.[N].createTime.month
    integer    -
  lifecycleState.extAttrs.[N].createTime.nanos
    integer    -
  lifecycleState.extAttrs.[N].createTime.seconds
    integer    -
  lifecycleState.extAttrs.[N].createTime.time
    integer    -
  lifecycleState.extAttrs.[N].createTime.timezoneOffset
    integer    -
  lifecycleState.extAttrs.[N].createTime.year
    integer    -
  lifecycleState.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.extAttrs.[N].id
    integer    ID
  lifecycleState.extAttrs.[N].lastUpdateTime.date
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.day
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.hours
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.month
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.time
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  lifecycleState.extAttrs.[N].lastUpdateTime.year
    integer    -
  lifecycleState.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.extAttrs.[N].name
    string    名称
  lifecycleState.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  lifecycleState.extAttrs.[N].rdmExtensionType
    string    扩展类型
  lifecycleState.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleState.extAttrs.[N].tenant.className
    string    类名
  lifecycleState.extAttrs.[N].tenant.code
    string    租户编码
  lifecycleState.extAttrs.[N].tenant.createTime.date
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.day
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.hours
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.minutes
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.month
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.nanos
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.seconds
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.time
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  lifecycleState.extAttrs.[N].tenant.createTime.year
    integer    -
  lifecycleState.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  lifecycleState.extAttrs.[N].tenant.description
    string    描述
  lifecycleState.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  lifecycleState.extAttrs.[N].tenant.id
    integer    ID
  lifecycleState.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleState.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  lifecycleState.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.extAttrs.[N].tenant.name
    string    名称
  lifecycleState.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleState.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  lifecycleState.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleState.extAttrs.[N].tenant.securityLevel
    string    安全密级
  lifecycleState.extAttrs.[N].type
    string    类型
  lifecycleState.extAttrs.[N].value
    object    值
  lifecycleState.id
    integer    ID
  lifecycleState.internalName
    string    内部名称
  lifecycleState.lastUpdateTime.date
    integer    -
  lifecycleState.lastUpdateTime.day
    integer    -
  lifecycleState.lastUpdateTime.hours
    integer    -
  lifecycleState.lastUpdateTime.minutes
    integer    -
  lifecycleState.lastUpdateTime.month
    integer    -
  lifecycleState.lastUpdateTime.nanos
    integer    -
  lifecycleState.lastUpdateTime.seconds
    integer    -
  lifecycleState.lastUpdateTime.time
    integer    -
  lifecycleState.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleState.lastUpdateTime.year
    integer    -
  lifecycleState.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.name
    string    中文名称
  lifecycleState.nameEn
    string    英文名称
  lifecycleState.rdmDeleteFlag
    integer    是否删除标识
  lifecycleState.rdmExtensionType
    string    扩展类型
  lifecycleState.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleState.tenant.className
    string    类名
  lifecycleState.tenant.code
    string    租户编码
  lifecycleState.tenant.createTime.date
    integer    -
  lifecycleState.tenant.createTime.day
    integer    -
  lifecycleState.tenant.createTime.hours
    integer    -
  lifecycleState.tenant.createTime.minutes
    integer    -
  lifecycleState.tenant.createTime.month
    integer    -
  lifecycleState.tenant.createTime.nanos
    integer    -
  lifecycleState.tenant.createTime.seconds
    integer    -
  lifecycleState.tenant.createTime.time
    integer    -
  lifecycleState.tenant.createTime.timezoneOffset
    integer    -
  lifecycleState.tenant.createTime.year
    integer    -
  lifecycleState.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.tenant.dataSource
    string    租户使用的数据源名称
  lifecycleState.tenant.description
    string    描述
  lifecycleState.tenant.disableFlag
    boolean    失效标识
  lifecycleState.tenant.id
    integer    ID
  lifecycleState.tenant.kiaguid
    string    KIA密级
  lifecycleState.tenant.lastUpdateTime.date
    integer    -
  lifecycleState.tenant.lastUpdateTime.day
    integer    -
  lifecycleState.tenant.lastUpdateTime.hours
    integer    -
  lifecycleState.tenant.lastUpdateTime.minutes
    integer    -
  lifecycleState.tenant.lastUpdateTime.month
    integer    -
  lifecycleState.tenant.lastUpdateTime.nanos
    integer    -
  lifecycleState.tenant.lastUpdateTime.seconds
    integer    -
  lifecycleState.tenant.lastUpdateTime.time
    integer    -
  lifecycleState.tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleState.tenant.lastUpdateTime.year
    integer    -
  lifecycleState.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleState.tenant.name
    string    名称
  lifecycleState.tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleState.tenant.rdmExtensionType
    string    扩展类型
  lifecycleState.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleState.tenant.securityLevel
    string    安全密级
  lifecycleTemplate.branch.className
    string    类名
  lifecycleTemplate.branch.createTime.date
    integer    -
  lifecycleTemplate.branch.createTime.day
    integer    -
  lifecycleTemplate.branch.createTime.hours
    integer    -
  lifecycleTemplate.branch.createTime.minutes
    integer    -
  lifecycleTemplate.branch.createTime.month
    integer    -
  lifecycleTemplate.branch.createTime.nanos
    integer    -
  lifecycleTemplate.branch.createTime.seconds
    integer    -
  lifecycleTemplate.branch.createTime.time
    integer    -
  lifecycleTemplate.branch.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.branch.createTime.year
    integer    -
  lifecycleTemplate.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.branch.id
    integer    ID
  lifecycleTemplate.branch.lastUpdateTime.date
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.day
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.month
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.time
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.branch.lastUpdateTime.year
    integer    -
  lifecycleTemplate.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.branch.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.branch.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.branch.tenant.className
    string    类名
  lifecycleTemplate.branch.tenant.code
    string    租户编码
  lifecycleTemplate.branch.tenant.createTime.date
    integer    -
  lifecycleTemplate.branch.tenant.createTime.day
    integer    -
  lifecycleTemplate.branch.tenant.createTime.hours
    integer    -
  lifecycleTemplate.branch.tenant.createTime.minutes
    integer    -
  lifecycleTemplate.branch.tenant.createTime.month
    integer    -
  lifecycleTemplate.branch.tenant.createTime.nanos
    integer    -
  lifecycleTemplate.branch.tenant.createTime.seconds
    integer    -
  lifecycleTemplate.branch.tenant.createTime.time
    integer    -
  lifecycleTemplate.branch.tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.branch.tenant.createTime.year
    integer    -
  lifecycleTemplate.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.branch.tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.branch.tenant.description
    string    描述
  lifecycleTemplate.branch.tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.branch.tenant.id
    integer    ID
  lifecycleTemplate.branch.tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.branch.tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.branch.tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.branch.tenant.name
    string    名称
  lifecycleTemplate.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.branch.tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.branch.tenant.securityLevel
    string    安全密级
  lifecycleTemplate.branch.version
    string    大版本号
  lifecycleTemplate.checkOutTime.date
    integer    -
  lifecycleTemplate.checkOutTime.day
    integer    -
  lifecycleTemplate.checkOutTime.hours
    integer    -
  lifecycleTemplate.checkOutTime.minutes
    integer    -
  lifecycleTemplate.checkOutTime.month
    integer    -
  lifecycleTemplate.checkOutTime.nanos
    integer    -
  lifecycleTemplate.checkOutTime.seconds
    integer    -
  lifecycleTemplate.checkOutTime.time
    integer    -
  lifecycleTemplate.checkOutTime.timezoneOffset
    integer    -
  lifecycleTemplate.checkOutTime.year
    integer    -
  lifecycleTemplate.checkOutUserName
    string    检出人
  lifecycleTemplate.className
    string    类名
  lifecycleTemplate.createTime.date
    integer    -
  lifecycleTemplate.createTime.day
    integer    -
  lifecycleTemplate.createTime.hours
    integer    -
  lifecycleTemplate.createTime.minutes
    integer    -
  lifecycleTemplate.createTime.month
    integer    -
  lifecycleTemplate.createTime.nanos
    integer    -
  lifecycleTemplate.createTime.seconds
    integer    -
  lifecycleTemplate.createTime.time
    integer    -
  lifecycleTemplate.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.createTime.year
    integer    -
  lifecycleTemplate.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.description
    string    描述
  lifecycleTemplate.descriptionEn
    string    英文描述
  lifecycleTemplate.extAttrMap
    object    -
  lifecycleTemplate.extAttrs.[N].className
    string    类名
  lifecycleTemplate.extAttrs.[N].createTime.date
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.day
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.hours
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.minutes
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.month
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.nanos
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.seconds
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.time
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.timezoneOffset
    integer    -
  lifecycleTemplate.extAttrs.[N].createTime.year
    integer    -
  lifecycleTemplate.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.extAttrs.[N].id
    integer    ID
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.date
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.day
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.hours
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.month
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.time
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.extAttrs.[N].lastUpdateTime.year
    integer    -
  lifecycleTemplate.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.extAttrs.[N].name
    string    名称
  lifecycleTemplate.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.extAttrs.[N].rdmExtensionType
    string    扩展类型
  lifecycleTemplate.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.extAttrs.[N].tenant.className
    string    类名
  lifecycleTemplate.extAttrs.[N].tenant.code
    string    租户编码
  lifecycleTemplate.extAttrs.[N].tenant.createTime.date
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.day
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.hours
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.minutes
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.month
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.nanos
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.seconds
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.time
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.createTime.year
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.extAttrs.[N].tenant.description
    string    描述
  lifecycleTemplate.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.extAttrs.[N].tenant.id
    integer    ID
  lifecycleTemplate.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.extAttrs.[N].tenant.name
    string    名称
  lifecycleTemplate.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.extAttrs.[N].tenant.securityLevel
    string    安全密级
  lifecycleTemplate.extAttrs.[N].type
    string    类型
  lifecycleTemplate.extAttrs.[N].value
    object    值
  lifecycleTemplate.id
    integer    ID
  lifecycleTemplate.iteration
    integer    迭代版本
  lifecycleTemplate.kiaguid
    string    KIA密级
  lifecycleTemplate.lastUpdateTime.date
    integer    -
  lifecycleTemplate.lastUpdateTime.day
    integer    -
  lifecycleTemplate.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lastUpdateTime.month
    integer    -
  lifecycleTemplate.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lastUpdateTime.time
    integer    -
  lifecycleTemplate.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lastUpdateTime.year
    integer    -
  lifecycleTemplate.latest
    boolean    最新有效
  lifecycleTemplate.latestIteration
    boolean    最新迭代
  lifecycleTemplate.latestVersion
    boolean    最新版本
  lifecycleTemplate.lifecyclePhaseList.[N].className
    string    类名
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].createTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].description
    string    描述
  lifecycleTemplate.lifecyclePhaseList.[N].id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].name
    string    名称
  lifecycleTemplate.lifecyclePhaseList.[N].order
    integer    顺序
  lifecycleTemplate.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  lifecycleTemplate.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  lifecycleTemplate.lifecyclePhaseList.[N].state.businessCode
    string    编码
  lifecycleTemplate.lifecyclePhaseList.[N].state.className
    string    类名
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.description
    string    中文描述
  lifecycleTemplate.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  lifecycleTemplate.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  lifecycleTemplate.lifecyclePhaseList.[N].state.id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.name
    string    中文名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  lifecycleTemplate.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  lifecycleTemplate.lifecyclePhaseList.[N].template.clazz
    string    类名称
  lifecycleTemplate.lifecyclePhaseList.[N].template.id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.className
    string    类名
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.description
    string    描述
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.id
    integer    ID
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.name
    string    名称
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  lifecycleTemplate.master.businessCode
    string    编码
  lifecycleTemplate.master.category
    string    分类
  lifecycleTemplate.master.className
    string    类名
  lifecycleTemplate.master.createTime.date
    integer    -
  lifecycleTemplate.master.createTime.day
    integer    -
  lifecycleTemplate.master.createTime.hours
    integer    -
  lifecycleTemplate.master.createTime.minutes
    integer    -
  lifecycleTemplate.master.createTime.month
    integer    -
  lifecycleTemplate.master.createTime.nanos
    integer    -
  lifecycleTemplate.master.createTime.seconds
    integer    -
  lifecycleTemplate.master.createTime.time
    integer    -
  lifecycleTemplate.master.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.master.createTime.year
    integer    -
  lifecycleTemplate.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.master.disableFlag
    boolean    失效标识
  lifecycleTemplate.master.disabledTime.date
    integer    -
  lifecycleTemplate.master.disabledTime.day
    integer    -
  lifecycleTemplate.master.disabledTime.hours
    integer    -
  lifecycleTemplate.master.disabledTime.minutes
    integer    -
  lifecycleTemplate.master.disabledTime.month
    integer    -
  lifecycleTemplate.master.disabledTime.nanos
    integer    -
  lifecycleTemplate.master.disabledTime.seconds
    integer    -
  lifecycleTemplate.master.disabledTime.time
    integer    -
  lifecycleTemplate.master.disabledTime.timezoneOffset
    integer    -
  lifecycleTemplate.master.disabledTime.year
    integer    -
  lifecycleTemplate.master.enabledTime.date
    integer    -
  lifecycleTemplate.master.enabledTime.day
    integer    -
  lifecycleTemplate.master.enabledTime.hours
    integer    -
  lifecycleTemplate.master.enabledTime.minutes
    integer    -
  lifecycleTemplate.master.enabledTime.month
    integer    -
  lifecycleTemplate.master.enabledTime.nanos
    integer    -
  lifecycleTemplate.master.enabledTime.seconds
    integer    -
  lifecycleTemplate.master.enabledTime.time
    integer    -
  lifecycleTemplate.master.enabledTime.timezoneOffset
    integer    -
  lifecycleTemplate.master.enabledTime.year
    integer    -
  lifecycleTemplate.master.id
    integer    ID
  lifecycleTemplate.master.lastUpdateTime.date
    integer    -
  lifecycleTemplate.master.lastUpdateTime.day
    integer    -
  lifecycleTemplate.master.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.master.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.master.lastUpdateTime.month
    integer    -
  lifecycleTemplate.master.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.master.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.master.lastUpdateTime.time
    integer    -
  lifecycleTemplate.master.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.master.lastUpdateTime.year
    integer    -
  lifecycleTemplate.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.master.name
    string    名称
  lifecycleTemplate.master.nameEn
    string    英文名称
  lifecycleTemplate.master.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.master.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.master.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.master.tenant.className
    string    类名
  lifecycleTemplate.master.tenant.code
    string    租户编码
  lifecycleTemplate.master.tenant.createTime.date
    integer    -
  lifecycleTemplate.master.tenant.createTime.day
    integer    -
  lifecycleTemplate.master.tenant.createTime.hours
    integer    -
  lifecycleTemplate.master.tenant.createTime.minutes
    integer    -
  lifecycleTemplate.master.tenant.createTime.month
    integer    -
  lifecycleTemplate.master.tenant.createTime.nanos
    integer    -
  lifecycleTemplate.master.tenant.createTime.seconds
    integer    -
  lifecycleTemplate.master.tenant.createTime.time
    integer    -
  lifecycleTemplate.master.tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.master.tenant.createTime.year
    integer    -
  lifecycleTemplate.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.master.tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.master.tenant.description
    string    描述
  lifecycleTemplate.master.tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.master.tenant.id
    integer    ID
  lifecycleTemplate.master.tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.master.tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.master.tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.master.tenant.name
    string    名称
  lifecycleTemplate.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.master.tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.master.tenant.securityLevel
    string    安全密级
  lifecycleTemplate.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.name
    string    名称
  lifecycleTemplate.nameEn
    string    英文名称
  lifecycleTemplate.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.reserved.[N]
    array<object>    保留字段
  lifecycleTemplate.securityLevel
    string    安全密级
  lifecycleTemplate.tenant.className
    string    类名
  lifecycleTemplate.tenant.code
    string    租户编码
  lifecycleTemplate.tenant.createTime.date
    integer    -
  lifecycleTemplate.tenant.createTime.day
    integer    -
  lifecycleTemplate.tenant.createTime.hours
    integer    -
  lifecycleTemplate.tenant.createTime.minutes
    integer    -
  lifecycleTemplate.tenant.createTime.month
    integer    -
  lifecycleTemplate.tenant.createTime.nanos
    integer    -
  lifecycleTemplate.tenant.createTime.seconds
    integer    -
  lifecycleTemplate.tenant.createTime.time
    integer    -
  lifecycleTemplate.tenant.createTime.timezoneOffset
    integer    -
  lifecycleTemplate.tenant.createTime.year
    integer    -
  lifecycleTemplate.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.tenant.dataSource
    string    租户使用的数据源名称
  lifecycleTemplate.tenant.description
    string    描述
  lifecycleTemplate.tenant.disableFlag
    boolean    失效标识
  lifecycleTemplate.tenant.id
    integer    ID
  lifecycleTemplate.tenant.kiaguid
    string    KIA密级
  lifecycleTemplate.tenant.lastUpdateTime.date
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.day
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.hours
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.minutes
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.month
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.nanos
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.seconds
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.time
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecycleTemplate.tenant.lastUpdateTime.year
    integer    -
  lifecycleTemplate.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecycleTemplate.tenant.name
    string    名称
  lifecycleTemplate.tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecycleTemplate.tenant.rdmExtensionType
    string    扩展类型
  lifecycleTemplate.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecycleTemplate.tenant.securityLevel
    string    安全密级
  lifecycleTemplate.version
    string    版本号
  lifecycleTemplate.versionCode
    integer    业务版本内码
  lifecycleTemplate.workingCopy
    boolean    是否已检出
  lifecycleTemplate.workingState.alias
    string    -
  lifecycleTemplate.workingState.cnName
    string    中文名称
  lifecycleTemplate.workingState.code
    string    编码
  lifecycleTemplate.workingState.enName
    string    英文名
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
  master.servNumber
    string    服务编码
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
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameEn
    string    英文名称
  needRefresh
    boolean    是否需要更新
  owner
    string    服务拥有者
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  securityLevel
    string    安全密级
  step
    integer    链路的第几步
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
    string    版本号
  versionCode
    integer    业务版本内码
  workingCopy
    boolean    是否已检出
  workingState.alias
    string    -
  workingState.cnName
    string    中文名称
  workingState.code
    string    编码
  workingState.enName
    string    英文名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch": {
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
    },
    "version": "string"
  },
  "checkOutTime": {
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
  "checkOutUserName": "string",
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
  "dmentityVersion": "string",
  "dmentityVersionName": "string",
  "esindexId": "string",
  "graphId": "string",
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
  "latestIteration": true,
  "latestVersion": true,
  "lifecycleState": {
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
  "lifecycleTemplate": {
    "branch": {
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
      },
      "version": "string"
    },
    "checkOutTime": {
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
    "checkOutUserName": "string",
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
    "latestIteration": true,
    "latestVersion": true,
    "lifecyclePhaseList": [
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
    ],
    "master": {
      "businessCode": "string",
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
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
    "reserved": [
      {}
    ],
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
    "version": "string",
    "versionCode": 0,
    "workingCopy": true,
    "workingState": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    }
  },
  "master": {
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
    "servNumber": "string",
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
  "modifier": "string",
  "name": "string",
  "nameEn": "string",
  "needRefresh": false,
  "owner": "string",
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "securityLevel": "string",
  "step": 0,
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
  "versionCode": 0,
  "workingCopy": true,
  "workingState": {
    "alias": "string",
    "cnName": "string",
    "code": "string",
    "enName": "string"
  }
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
