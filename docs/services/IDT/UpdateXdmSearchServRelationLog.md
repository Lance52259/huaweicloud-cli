# UpdateXdmSearchServRelationLog

update

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServRelationLog/update`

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
  --params.graphStr.[N]
    optional    array<object>    body    图中实体JSON串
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
  --params.nameEn
    optional    string    body    英文名称
  --params.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.refreshStr.[N]
    optional    array<object>    body    待刷新JSON串
  --params.searchServ.clazz
    optional    string    body    类名称
  --params.searchServ.id
    optional    integer    body    ID
  --params.securityLevel
    optional    string    body    安全级别
```

## 请求示例

1. 执行 `hcloud IDT UpdateXdmSearchServRelationLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateXdmSearchServRelationLog --skeleton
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
      "graphStr": [
        {}
      ],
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
      "nameEn": "value",
      "needSetNullAttrs": [
        {}
      ],
      "rdmExtensionType": "value",
      "refreshStr": [
        {}
      ],
      "searchServ": {
        "clazz": "value",
        "id": 1
      },
      "securityLevel": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT UpdateXdmSearchServRelationLog --cli-profile=profileName --cli-jsonInput=request.json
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
  graphStr.[N]
    array<object>    图中实体JSON串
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
  nameEn
    string    英文名称
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  refreshStr.[N]
    array<object>    待刷新JSON串
  searchServ.branch.className
    string    类名
  searchServ.branch.createTime.date
    integer    -
  searchServ.branch.createTime.day
    integer    -
  searchServ.branch.createTime.hours
    integer    -
  searchServ.branch.createTime.minutes
    integer    -
  searchServ.branch.createTime.month
    integer    -
  searchServ.branch.createTime.nanos
    integer    -
  searchServ.branch.createTime.seconds
    integer    -
  searchServ.branch.createTime.time
    integer    -
  searchServ.branch.createTime.timezoneOffset
    integer    -
  searchServ.branch.createTime.year
    integer    -
  searchServ.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.branch.id
    integer    ID
  searchServ.branch.lastUpdateTime.date
    integer    -
  searchServ.branch.lastUpdateTime.day
    integer    -
  searchServ.branch.lastUpdateTime.hours
    integer    -
  searchServ.branch.lastUpdateTime.minutes
    integer    -
  searchServ.branch.lastUpdateTime.month
    integer    -
  searchServ.branch.lastUpdateTime.nanos
    integer    -
  searchServ.branch.lastUpdateTime.seconds
    integer    -
  searchServ.branch.lastUpdateTime.time
    integer    -
  searchServ.branch.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.branch.lastUpdateTime.year
    integer    -
  searchServ.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.branch.rdmDeleteFlag
    integer    是否删除标识
  searchServ.branch.rdmExtensionType
    string    扩展类型
  searchServ.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.branch.tenant.className
    string    类名
  searchServ.branch.tenant.code
    string    租户编码
  searchServ.branch.tenant.createTime.date
    integer    -
  searchServ.branch.tenant.createTime.day
    integer    -
  searchServ.branch.tenant.createTime.hours
    integer    -
  searchServ.branch.tenant.createTime.minutes
    integer    -
  searchServ.branch.tenant.createTime.month
    integer    -
  searchServ.branch.tenant.createTime.nanos
    integer    -
  searchServ.branch.tenant.createTime.seconds
    integer    -
  searchServ.branch.tenant.createTime.time
    integer    -
  searchServ.branch.tenant.createTime.timezoneOffset
    integer    -
  searchServ.branch.tenant.createTime.year
    integer    -
  searchServ.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.branch.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.branch.tenant.description
    string    描述
  searchServ.branch.tenant.disableFlag
    boolean    失效标识
  searchServ.branch.tenant.id
    integer    ID
  searchServ.branch.tenant.kiaguid
    string    KIA密级
  searchServ.branch.tenant.lastUpdateTime.date
    integer    -
  searchServ.branch.tenant.lastUpdateTime.day
    integer    -
  searchServ.branch.tenant.lastUpdateTime.hours
    integer    -
  searchServ.branch.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.branch.tenant.lastUpdateTime.month
    integer    -
  searchServ.branch.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.branch.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.branch.tenant.lastUpdateTime.time
    integer    -
  searchServ.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.branch.tenant.lastUpdateTime.year
    integer    -
  searchServ.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.branch.tenant.name
    string    名称
  searchServ.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.branch.tenant.rdmExtensionType
    string    扩展类型
  searchServ.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.branch.tenant.securityLevel
    string    安全密级
  searchServ.branch.version
    string    大版本号
  searchServ.checkOutTime.date
    integer    -
  searchServ.checkOutTime.day
    integer    -
  searchServ.checkOutTime.hours
    integer    -
  searchServ.checkOutTime.minutes
    integer    -
  searchServ.checkOutTime.month
    integer    -
  searchServ.checkOutTime.nanos
    integer    -
  searchServ.checkOutTime.seconds
    integer    -
  searchServ.checkOutTime.time
    integer    -
  searchServ.checkOutTime.timezoneOffset
    integer    -
  searchServ.checkOutTime.year
    integer    -
  searchServ.checkOutUserName
    string    检出人
  searchServ.className
    string    类名
  searchServ.createTime.date
    integer    -
  searchServ.createTime.day
    integer    -
  searchServ.createTime.hours
    integer    -
  searchServ.createTime.minutes
    integer    -
  searchServ.createTime.month
    integer    -
  searchServ.createTime.nanos
    integer    -
  searchServ.createTime.seconds
    integer    -
  searchServ.createTime.time
    integer    -
  searchServ.createTime.timezoneOffset
    integer    -
  searchServ.createTime.year
    integer    -
  searchServ.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.description
    string    描述
  searchServ.descriptionEn
    string    英文描述
  searchServ.disableFlag
    boolean    失效标识
  searchServ.dmentityVersion
    string    对应typedefinition中的entityversion
  searchServ.dmentityVersionName
    string    实体名称
  searchServ.esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  searchServ.graphId
    string    关联图id
  searchServ.id
    integer    ID
  searchServ.iteration
    integer    迭代版本
  searchServ.kiaguid
    string    KIA密级
  searchServ.lastUpdateTime.date
    integer    -
  searchServ.lastUpdateTime.day
    integer    -
  searchServ.lastUpdateTime.hours
    integer    -
  searchServ.lastUpdateTime.minutes
    integer    -
  searchServ.lastUpdateTime.month
    integer    -
  searchServ.lastUpdateTime.nanos
    integer    -
  searchServ.lastUpdateTime.seconds
    integer    -
  searchServ.lastUpdateTime.time
    integer    -
  searchServ.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lastUpdateTime.year
    integer    -
  searchServ.latest
    boolean    最新有效
  searchServ.latestIteration
    boolean    最新迭代
  searchServ.latestVersion
    boolean    最新版本
  searchServ.lifecycleState.businessCode
    string    编码
  searchServ.lifecycleState.className
    string    类名
  searchServ.lifecycleState.createTime.date
    integer    -
  searchServ.lifecycleState.createTime.day
    integer    -
  searchServ.lifecycleState.createTime.hours
    integer    -
  searchServ.lifecycleState.createTime.minutes
    integer    -
  searchServ.lifecycleState.createTime.month
    integer    -
  searchServ.lifecycleState.createTime.nanos
    integer    -
  searchServ.lifecycleState.createTime.seconds
    integer    -
  searchServ.lifecycleState.createTime.time
    integer    -
  searchServ.lifecycleState.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.createTime.year
    integer    -
  searchServ.lifecycleState.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.description
    string    中文描述
  searchServ.lifecycleState.descriptionEn
    string    英文描述
  searchServ.lifecycleState.disableFlag
    boolean    失效标识
  searchServ.lifecycleState.extAttrMap
    object    -
  searchServ.lifecycleState.extAttrs.[N].className
    string    类名
  searchServ.lifecycleState.extAttrs.[N].createTime.date
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.day
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.hours
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.minutes
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.month
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.nanos
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.seconds
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.time
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.extAttrs.[N].createTime.year
    integer    -
  searchServ.lifecycleState.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.extAttrs.[N].id
    integer    ID
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServ.lifecycleState.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.extAttrs.[N].name
    string    名称
  searchServ.lifecycleState.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleState.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServ.lifecycleState.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleState.extAttrs.[N].tenant.className
    string    类名
  searchServ.lifecycleState.extAttrs.[N].tenant.code
    string    租户编码
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleState.extAttrs.[N].tenant.description
    string    描述
  searchServ.lifecycleState.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleState.extAttrs.[N].tenant.id
    integer    ID
  searchServ.lifecycleState.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleState.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.extAttrs.[N].tenant.name
    string    名称
  searchServ.lifecycleState.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleState.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleState.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleState.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServ.lifecycleState.extAttrs.[N].type
    string    类型
  searchServ.lifecycleState.extAttrs.[N].value
    object    值
  searchServ.lifecycleState.id
    integer    ID
  searchServ.lifecycleState.internalName
    string    内部名称
  searchServ.lifecycleState.lastUpdateTime.date
    integer    -
  searchServ.lifecycleState.lastUpdateTime.day
    integer    -
  searchServ.lifecycleState.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleState.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleState.lastUpdateTime.month
    integer    -
  searchServ.lifecycleState.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleState.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleState.lastUpdateTime.time
    integer    -
  searchServ.lifecycleState.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.lastUpdateTime.year
    integer    -
  searchServ.lifecycleState.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.name
    string    中文名称
  searchServ.lifecycleState.nameEn
    string    英文名称
  searchServ.lifecycleState.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleState.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleState.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleState.tenant.className
    string    类名
  searchServ.lifecycleState.tenant.code
    string    租户编码
  searchServ.lifecycleState.tenant.createTime.date
    integer    -
  searchServ.lifecycleState.tenant.createTime.day
    integer    -
  searchServ.lifecycleState.tenant.createTime.hours
    integer    -
  searchServ.lifecycleState.tenant.createTime.minutes
    integer    -
  searchServ.lifecycleState.tenant.createTime.month
    integer    -
  searchServ.lifecycleState.tenant.createTime.nanos
    integer    -
  searchServ.lifecycleState.tenant.createTime.seconds
    integer    -
  searchServ.lifecycleState.tenant.createTime.time
    integer    -
  searchServ.lifecycleState.tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.tenant.createTime.year
    integer    -
  searchServ.lifecycleState.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleState.tenant.description
    string    描述
  searchServ.lifecycleState.tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleState.tenant.id
    integer    ID
  searchServ.lifecycleState.tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleState.tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleState.tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleState.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleState.tenant.name
    string    名称
  searchServ.lifecycleState.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleState.tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleState.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleState.tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.branch.className
    string    类名
  searchServ.lifecycleTemplate.branch.createTime.date
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.day
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.month
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.time
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.branch.createTime.year
    integer    -
  searchServ.lifecycleTemplate.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.branch.id
    integer    ID
  searchServ.lifecycleTemplate.branch.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.branch.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.branch.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.branch.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.branch.tenant.className
    string    类名
  searchServ.lifecycleTemplate.branch.tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.branch.tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.branch.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.branch.tenant.description
    string    描述
  searchServ.lifecycleTemplate.branch.tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.branch.tenant.id
    integer    ID
  searchServ.lifecycleTemplate.branch.tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.branch.tenant.name
    string    名称
  searchServ.lifecycleTemplate.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.branch.tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.branch.tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.branch.version
    string    大版本号
  searchServ.lifecycleTemplate.checkOutTime.date
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.day
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.hours
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.minutes
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.month
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.nanos
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.seconds
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.time
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.checkOutTime.year
    integer    -
  searchServ.lifecycleTemplate.checkOutUserName
    string    检出人
  searchServ.lifecycleTemplate.className
    string    类名
  searchServ.lifecycleTemplate.createTime.date
    integer    -
  searchServ.lifecycleTemplate.createTime.day
    integer    -
  searchServ.lifecycleTemplate.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.createTime.month
    integer    -
  searchServ.lifecycleTemplate.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.createTime.time
    integer    -
  searchServ.lifecycleTemplate.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.createTime.year
    integer    -
  searchServ.lifecycleTemplate.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.description
    string    描述
  searchServ.lifecycleTemplate.descriptionEn
    string    英文描述
  searchServ.lifecycleTemplate.extAttrMap
    object    -
  searchServ.lifecycleTemplate.extAttrs.[N].className
    string    类名
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.date
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.day
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.hours
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.month
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.time
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].createTime.year
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.extAttrs.[N].id
    integer    ID
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.extAttrs.[N].name
    string    名称
  searchServ.lifecycleTemplate.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.className
    string    类名
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.description
    string    描述
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.id
    integer    ID
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.name
    string    名称
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.extAttrs.[N].type
    string    类型
  searchServ.lifecycleTemplate.extAttrs.[N].value
    object    值
  searchServ.lifecycleTemplate.id
    integer    ID
  searchServ.lifecycleTemplate.iteration
    integer    迭代版本
  searchServ.lifecycleTemplate.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.latest
    boolean    最新有效
  searchServ.lifecycleTemplate.latestIteration
    boolean    最新迭代
  searchServ.lifecycleTemplate.latestVersion
    boolean    最新版本
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].className
    string    类名
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].createTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].description
    string    描述
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].name
    string    名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].order
    integer    顺序
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.businessCode
    string    编码
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.className
    string    类名
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.description
    string    中文描述
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.name
    string    中文名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].template.clazz
    string    类名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].template.id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.className
    string    类名
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.description
    string    描述
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.id
    integer    ID
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.name
    string    名称
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.master.businessCode
    string    编码
  searchServ.lifecycleTemplate.master.category
    string    分类
  searchServ.lifecycleTemplate.master.className
    string    类名
  searchServ.lifecycleTemplate.master.createTime.date
    integer    -
  searchServ.lifecycleTemplate.master.createTime.day
    integer    -
  searchServ.lifecycleTemplate.master.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.master.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.master.createTime.month
    integer    -
  searchServ.lifecycleTemplate.master.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.master.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.master.createTime.time
    integer    -
  searchServ.lifecycleTemplate.master.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.master.createTime.year
    integer    -
  searchServ.lifecycleTemplate.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.master.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.master.disabledTime.date
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.day
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.hours
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.minutes
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.month
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.nanos
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.seconds
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.time
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.master.disabledTime.year
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.date
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.day
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.hours
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.minutes
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.month
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.nanos
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.seconds
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.time
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.master.enabledTime.year
    integer    -
  searchServ.lifecycleTemplate.master.id
    integer    ID
  searchServ.lifecycleTemplate.master.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.master.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.master.name
    string    名称
  searchServ.lifecycleTemplate.master.nameEn
    string    英文名称
  searchServ.lifecycleTemplate.master.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.master.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.master.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.master.tenant.className
    string    类名
  searchServ.lifecycleTemplate.master.tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.master.tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.master.tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.master.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.master.tenant.description
    string    描述
  searchServ.lifecycleTemplate.master.tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.master.tenant.id
    integer    ID
  searchServ.lifecycleTemplate.master.tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.master.tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.master.tenant.name
    string    名称
  searchServ.lifecycleTemplate.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.master.tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.master.tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.name
    string    名称
  searchServ.lifecycleTemplate.nameEn
    string    英文名称
  searchServ.lifecycleTemplate.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.reserved.[N]
    array<object>    保留字段
  searchServ.lifecycleTemplate.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.tenant.className
    string    类名
  searchServ.lifecycleTemplate.tenant.code
    string    租户编码
  searchServ.lifecycleTemplate.tenant.createTime.date
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.day
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.hours
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.minutes
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.month
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.nanos
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.seconds
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.time
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.tenant.createTime.year
    integer    -
  searchServ.lifecycleTemplate.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.lifecycleTemplate.tenant.description
    string    描述
  searchServ.lifecycleTemplate.tenant.disableFlag
    boolean    失效标识
  searchServ.lifecycleTemplate.tenant.id
    integer    ID
  searchServ.lifecycleTemplate.tenant.kiaguid
    string    KIA密级
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.date
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.day
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.hours
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.month
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.time
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.lifecycleTemplate.tenant.lastUpdateTime.year
    integer    -
  searchServ.lifecycleTemplate.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.lifecycleTemplate.tenant.name
    string    名称
  searchServ.lifecycleTemplate.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.lifecycleTemplate.tenant.rdmExtensionType
    string    扩展类型
  searchServ.lifecycleTemplate.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.lifecycleTemplate.tenant.securityLevel
    string    安全密级
  searchServ.lifecycleTemplate.version
    string    版本号
  searchServ.lifecycleTemplate.versionCode
    integer    业务版本内码
  searchServ.lifecycleTemplate.workingCopy
    boolean    是否已检出
  searchServ.lifecycleTemplate.workingState.alias
    string    -
  searchServ.lifecycleTemplate.workingState.cnName
    string    中文名称
  searchServ.lifecycleTemplate.workingState.code
    string    编码
  searchServ.lifecycleTemplate.workingState.enName
    string    英文名
  searchServ.master.className
    string    类名
  searchServ.master.createTime.date
    integer    -
  searchServ.master.createTime.day
    integer    -
  searchServ.master.createTime.hours
    integer    -
  searchServ.master.createTime.minutes
    integer    -
  searchServ.master.createTime.month
    integer    -
  searchServ.master.createTime.nanos
    integer    -
  searchServ.master.createTime.seconds
    integer    -
  searchServ.master.createTime.time
    integer    -
  searchServ.master.createTime.timezoneOffset
    integer    -
  searchServ.master.createTime.year
    integer    -
  searchServ.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.master.id
    integer    ID
  searchServ.master.lastUpdateTime.date
    integer    -
  searchServ.master.lastUpdateTime.day
    integer    -
  searchServ.master.lastUpdateTime.hours
    integer    -
  searchServ.master.lastUpdateTime.minutes
    integer    -
  searchServ.master.lastUpdateTime.month
    integer    -
  searchServ.master.lastUpdateTime.nanos
    integer    -
  searchServ.master.lastUpdateTime.seconds
    integer    -
  searchServ.master.lastUpdateTime.time
    integer    -
  searchServ.master.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.master.lastUpdateTime.year
    integer    -
  searchServ.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.master.rdmDeleteFlag
    integer    是否删除标识
  searchServ.master.rdmExtensionType
    string    扩展类型
  searchServ.master.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.master.servNumber
    string    服务编码
  searchServ.master.tenant.className
    string    类名
  searchServ.master.tenant.code
    string    租户编码
  searchServ.master.tenant.createTime.date
    integer    -
  searchServ.master.tenant.createTime.day
    integer    -
  searchServ.master.tenant.createTime.hours
    integer    -
  searchServ.master.tenant.createTime.minutes
    integer    -
  searchServ.master.tenant.createTime.month
    integer    -
  searchServ.master.tenant.createTime.nanos
    integer    -
  searchServ.master.tenant.createTime.seconds
    integer    -
  searchServ.master.tenant.createTime.time
    integer    -
  searchServ.master.tenant.createTime.timezoneOffset
    integer    -
  searchServ.master.tenant.createTime.year
    integer    -
  searchServ.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.master.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.master.tenant.description
    string    描述
  searchServ.master.tenant.disableFlag
    boolean    失效标识
  searchServ.master.tenant.id
    integer    ID
  searchServ.master.tenant.kiaguid
    string    KIA密级
  searchServ.master.tenant.lastUpdateTime.date
    integer    -
  searchServ.master.tenant.lastUpdateTime.day
    integer    -
  searchServ.master.tenant.lastUpdateTime.hours
    integer    -
  searchServ.master.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.master.tenant.lastUpdateTime.month
    integer    -
  searchServ.master.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.master.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.master.tenant.lastUpdateTime.time
    integer    -
  searchServ.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.master.tenant.lastUpdateTime.year
    integer    -
  searchServ.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.master.tenant.name
    string    名称
  searchServ.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.master.tenant.rdmExtensionType
    string    扩展类型
  searchServ.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.master.tenant.securityLevel
    string    安全密级
  searchServ.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.name
    string    名称
  searchServ.nameEn
    string    英文名称
  searchServ.needRefresh
    boolean    是否需要更新
  searchServ.owner
    string    服务拥有者
  searchServ.rdmDeleteFlag
    integer    是否删除标识
  searchServ.rdmExtensionType
    string    扩展类型
  searchServ.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.securityLevel
    string    安全密级
  searchServ.step
    integer    链路的第几步
  searchServ.tenant.className
    string    类名
  searchServ.tenant.code
    string    租户编码
  searchServ.tenant.createTime.date
    integer    -
  searchServ.tenant.createTime.day
    integer    -
  searchServ.tenant.createTime.hours
    integer    -
  searchServ.tenant.createTime.minutes
    integer    -
  searchServ.tenant.createTime.month
    integer    -
  searchServ.tenant.createTime.nanos
    integer    -
  searchServ.tenant.createTime.seconds
    integer    -
  searchServ.tenant.createTime.time
    integer    -
  searchServ.tenant.createTime.timezoneOffset
    integer    -
  searchServ.tenant.createTime.year
    integer    -
  searchServ.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.tenant.dataSource
    string    租户使用的数据源名称
  searchServ.tenant.description
    string    描述
  searchServ.tenant.disableFlag
    boolean    失效标识
  searchServ.tenant.id
    integer    ID
  searchServ.tenant.kiaguid
    string    KIA密级
  searchServ.tenant.lastUpdateTime.date
    integer    -
  searchServ.tenant.lastUpdateTime.day
    integer    -
  searchServ.tenant.lastUpdateTime.hours
    integer    -
  searchServ.tenant.lastUpdateTime.minutes
    integer    -
  searchServ.tenant.lastUpdateTime.month
    integer    -
  searchServ.tenant.lastUpdateTime.nanos
    integer    -
  searchServ.tenant.lastUpdateTime.seconds
    integer    -
  searchServ.tenant.lastUpdateTime.time
    integer    -
  searchServ.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServ.tenant.lastUpdateTime.year
    integer    -
  searchServ.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServ.tenant.name
    string    名称
  searchServ.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServ.tenant.rdmExtensionType
    string    扩展类型
  searchServ.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServ.tenant.securityLevel
    string    安全密级
  searchServ.version
    string    版本号
  searchServ.versionCode
    integer    业务版本内码
  searchServ.workingCopy
    boolean    是否已检出
  searchServ.workingState.alias
    string    -
  searchServ.workingState.cnName
    string    中文名称
  searchServ.workingState.code
    string    编码
  searchServ.workingState.enName
    string    英文名
  securityLevel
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
  "graphStr": [
    {}
  ],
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
  "nameEn": "string",
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "refreshStr": [
    {}
  ],
  "searchServ": {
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
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
