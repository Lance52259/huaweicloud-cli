# ShowXDmSearchServDefineApiXdmSearchServDefineApi

get

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServDefineAPI/get`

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
    optional    boolean    body    加密
  --params.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT ShowXDmSearchServDefineApiXdmSearchServDefineApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ShowXDmSearchServDefineApiXdmSearchServDefineApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "decrypt": true,
      "id": 1
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ShowXDmSearchServDefineApiXdmSearchServDefineApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apicenterInfoId
    string    api中心数据id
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
  loadDataSql
    string    保存自动生成数据接入的sql
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  relationPath
    string    保存服务配置选择的关系路径
  scriptBody
    string    脚本
  searchServDefine.branch.className
    string    类名
  searchServDefine.branch.createTime.date
    integer    -
  searchServDefine.branch.createTime.day
    integer    -
  searchServDefine.branch.createTime.hours
    integer    -
  searchServDefine.branch.createTime.minutes
    integer    -
  searchServDefine.branch.createTime.month
    integer    -
  searchServDefine.branch.createTime.nanos
    integer    -
  searchServDefine.branch.createTime.seconds
    integer    -
  searchServDefine.branch.createTime.time
    integer    -
  searchServDefine.branch.createTime.timezoneOffset
    integer    -
  searchServDefine.branch.createTime.year
    integer    -
  searchServDefine.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.branch.id
    integer    ID
  searchServDefine.branch.lastUpdateTime.date
    integer    -
  searchServDefine.branch.lastUpdateTime.day
    integer    -
  searchServDefine.branch.lastUpdateTime.hours
    integer    -
  searchServDefine.branch.lastUpdateTime.minutes
    integer    -
  searchServDefine.branch.lastUpdateTime.month
    integer    -
  searchServDefine.branch.lastUpdateTime.nanos
    integer    -
  searchServDefine.branch.lastUpdateTime.seconds
    integer    -
  searchServDefine.branch.lastUpdateTime.time
    integer    -
  searchServDefine.branch.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.branch.lastUpdateTime.year
    integer    -
  searchServDefine.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.branch.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.branch.rdmExtensionType
    string    扩展类型
  searchServDefine.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.branch.tenant.className
    string    类名
  searchServDefine.branch.tenant.code
    string    租户编码
  searchServDefine.branch.tenant.createTime.date
    integer    -
  searchServDefine.branch.tenant.createTime.day
    integer    -
  searchServDefine.branch.tenant.createTime.hours
    integer    -
  searchServDefine.branch.tenant.createTime.minutes
    integer    -
  searchServDefine.branch.tenant.createTime.month
    integer    -
  searchServDefine.branch.tenant.createTime.nanos
    integer    -
  searchServDefine.branch.tenant.createTime.seconds
    integer    -
  searchServDefine.branch.tenant.createTime.time
    integer    -
  searchServDefine.branch.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.branch.tenant.createTime.year
    integer    -
  searchServDefine.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.branch.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.branch.tenant.description
    string    描述
  searchServDefine.branch.tenant.disableFlag
    boolean    失效标识
  searchServDefine.branch.tenant.id
    integer    ID
  searchServDefine.branch.tenant.kiaguid
    string    KIA密级
  searchServDefine.branch.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.branch.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.branch.tenant.name
    string    名称
  searchServDefine.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.branch.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.branch.tenant.securityLevel
    string    安全密级
  searchServDefine.branch.version
    string    大版本号
  searchServDefine.checkOutTime.date
    integer    -
  searchServDefine.checkOutTime.day
    integer    -
  searchServDefine.checkOutTime.hours
    integer    -
  searchServDefine.checkOutTime.minutes
    integer    -
  searchServDefine.checkOutTime.month
    integer    -
  searchServDefine.checkOutTime.nanos
    integer    -
  searchServDefine.checkOutTime.seconds
    integer    -
  searchServDefine.checkOutTime.time
    integer    -
  searchServDefine.checkOutTime.timezoneOffset
    integer    -
  searchServDefine.checkOutTime.year
    integer    -
  searchServDefine.checkOutUserName
    string    检出人
  searchServDefine.className
    string    类名
  searchServDefine.createTime.date
    integer    -
  searchServDefine.createTime.day
    integer    -
  searchServDefine.createTime.hours
    integer    -
  searchServDefine.createTime.minutes
    integer    -
  searchServDefine.createTime.month
    integer    -
  searchServDefine.createTime.nanos
    integer    -
  searchServDefine.createTime.seconds
    integer    -
  searchServDefine.createTime.time
    integer    -
  searchServDefine.createTime.timezoneOffset
    integer    -
  searchServDefine.createTime.year
    integer    -
  searchServDefine.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.description
    string    描述
  searchServDefine.descriptionEn
    string    英文描述
  searchServDefine.disableFlag
    boolean    失效标识
  searchServDefine.dmentityVersion
    string    对应typedefinition中的entityversion
  searchServDefine.dmentityVersionName
    string    实体名称
  searchServDefine.esindexId
    string    es索引id，配置灵犀搜索后返回的索引id
  searchServDefine.graphId
    string    关联图id
  searchServDefine.id
    integer    ID
  searchServDefine.iteration
    integer    迭代版本
  searchServDefine.kiaguid
    string    KIA密级
  searchServDefine.lastUpdateTime.date
    integer    -
  searchServDefine.lastUpdateTime.day
    integer    -
  searchServDefine.lastUpdateTime.hours
    integer    -
  searchServDefine.lastUpdateTime.minutes
    integer    -
  searchServDefine.lastUpdateTime.month
    integer    -
  searchServDefine.lastUpdateTime.nanos
    integer    -
  searchServDefine.lastUpdateTime.seconds
    integer    -
  searchServDefine.lastUpdateTime.time
    integer    -
  searchServDefine.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lastUpdateTime.year
    integer    -
  searchServDefine.latest
    boolean    最新有效
  searchServDefine.latestIteration
    boolean    最新迭代
  searchServDefine.latestVersion
    boolean    最新版本
  searchServDefine.lifecycleState.businessCode
    string    编码
  searchServDefine.lifecycleState.className
    string    类名
  searchServDefine.lifecycleState.createTime.date
    integer    -
  searchServDefine.lifecycleState.createTime.day
    integer    -
  searchServDefine.lifecycleState.createTime.hours
    integer    -
  searchServDefine.lifecycleState.createTime.minutes
    integer    -
  searchServDefine.lifecycleState.createTime.month
    integer    -
  searchServDefine.lifecycleState.createTime.nanos
    integer    -
  searchServDefine.lifecycleState.createTime.seconds
    integer    -
  searchServDefine.lifecycleState.createTime.time
    integer    -
  searchServDefine.lifecycleState.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.createTime.year
    integer    -
  searchServDefine.lifecycleState.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.description
    string    中文描述
  searchServDefine.lifecycleState.descriptionEn
    string    英文描述
  searchServDefine.lifecycleState.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleState.extAttrMap
    object    -
  searchServDefine.lifecycleState.extAttrs.[N].className
    string    类名
  searchServDefine.lifecycleState.extAttrs.[N].createTime.date
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.day
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.hours
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.minutes
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.month
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.nanos
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.seconds
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.time
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].createTime.year
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.extAttrs.[N].id
    integer    ID
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.extAttrs.[N].name
    string    名称
  searchServDefine.lifecycleState.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleState.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleState.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleState.extAttrs.[N].tenant.className
    string    类名
  searchServDefine.lifecycleState.extAttrs.[N].tenant.code
    string    租户编码
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleState.extAttrs.[N].tenant.description
    string    描述
  searchServDefine.lifecycleState.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleState.extAttrs.[N].tenant.id
    integer    ID
  searchServDefine.lifecycleState.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleState.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.extAttrs.[N].tenant.name
    string    名称
  searchServDefine.lifecycleState.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleState.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleState.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleState.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleState.extAttrs.[N].type
    string    类型
  searchServDefine.lifecycleState.extAttrs.[N].value
    object    值
  searchServDefine.lifecycleState.id
    integer    ID
  searchServDefine.lifecycleState.internalName
    string    内部名称
  searchServDefine.lifecycleState.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleState.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.name
    string    中文名称
  searchServDefine.lifecycleState.nameEn
    string    英文名称
  searchServDefine.lifecycleState.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleState.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleState.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleState.tenant.className
    string    类名
  searchServDefine.lifecycleState.tenant.code
    string    租户编码
  searchServDefine.lifecycleState.tenant.createTime.date
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.day
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.month
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.time
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.tenant.createTime.year
    integer    -
  searchServDefine.lifecycleState.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleState.tenant.description
    string    描述
  searchServDefine.lifecycleState.tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleState.tenant.id
    integer    ID
  searchServDefine.lifecycleState.tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleState.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleState.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleState.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleState.tenant.name
    string    名称
  searchServDefine.lifecycleState.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleState.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleState.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleState.tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.branch.className
    string    类名
  searchServDefine.lifecycleTemplate.branch.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.branch.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.branch.id
    integer    ID
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.branch.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.branch.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.branch.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.branch.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.branch.tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.branch.tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.branch.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.branch.tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.branch.tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.branch.tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.branch.tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.branch.tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.branch.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.branch.tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.branch.version
    string    大版本号
  searchServDefine.lifecycleTemplate.checkOutTime.date
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.day
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.month
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.time
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.checkOutTime.year
    integer    -
  searchServDefine.lifecycleTemplate.checkOutUserName
    string    检出人
  searchServDefine.lifecycleTemplate.className
    string    类名
  searchServDefine.lifecycleTemplate.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.description
    string    描述
  searchServDefine.lifecycleTemplate.descriptionEn
    string    英文描述
  searchServDefine.lifecycleTemplate.extAttrMap
    object    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].className
    string    类名
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.extAttrs.[N].id
    integer    ID
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.extAttrs.[N].name
    string    名称
  searchServDefine.lifecycleTemplate.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.extAttrs.[N].type
    string    类型
  searchServDefine.lifecycleTemplate.extAttrs.[N].value
    object    值
  searchServDefine.lifecycleTemplate.id
    integer    ID
  searchServDefine.lifecycleTemplate.iteration
    integer    迭代版本
  searchServDefine.lifecycleTemplate.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.latest
    boolean    最新有效
  searchServDefine.lifecycleTemplate.latestIteration
    boolean    最新迭代
  searchServDefine.lifecycleTemplate.latestVersion
    boolean    最新版本
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].className
    string    类名
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].description
    string    描述
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].name
    string    名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].order
    integer    顺序
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.businessCode
    string    编码
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.className
    string    类名
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.description
    string    中文描述
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrMap
    object    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.internalName
    string    内部名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.name
    string    中文名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].template.clazz
    string    类名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].template.id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.master.businessCode
    string    编码
  searchServDefine.lifecycleTemplate.master.category
    string    分类
  searchServDefine.lifecycleTemplate.master.className
    string    类名
  searchServDefine.lifecycleTemplate.master.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.master.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.master.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.master.disabledTime.date
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.day
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.month
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.time
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.master.disabledTime.year
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.date
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.day
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.month
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.time
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.master.enabledTime.year
    integer    -
  searchServDefine.lifecycleTemplate.master.id
    integer    ID
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.master.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.master.name
    string    名称
  searchServDefine.lifecycleTemplate.master.nameEn
    string    英文名称
  searchServDefine.lifecycleTemplate.master.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.master.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.master.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.master.tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.master.tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.master.tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.master.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.master.tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.master.tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.master.tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.master.tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.master.tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.master.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.master.tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.name
    string    名称
  searchServDefine.lifecycleTemplate.nameEn
    string    英文名称
  searchServDefine.lifecycleTemplate.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.reserved.[N]
    array<object>    保留字段
  searchServDefine.lifecycleTemplate.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.tenant.className
    string    类名
  searchServDefine.lifecycleTemplate.tenant.code
    string    租户编码
  searchServDefine.lifecycleTemplate.tenant.createTime.date
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.day
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.month
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.time
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.tenant.createTime.year
    integer    -
  searchServDefine.lifecycleTemplate.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.lifecycleTemplate.tenant.description
    string    描述
  searchServDefine.lifecycleTemplate.tenant.disableFlag
    boolean    失效标识
  searchServDefine.lifecycleTemplate.tenant.id
    integer    ID
  searchServDefine.lifecycleTemplate.tenant.kiaguid
    string    KIA密级
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.lifecycleTemplate.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.lifecycleTemplate.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.lifecycleTemplate.tenant.name
    string    名称
  searchServDefine.lifecycleTemplate.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.lifecycleTemplate.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.lifecycleTemplate.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.lifecycleTemplate.tenant.securityLevel
    string    安全密级
  searchServDefine.lifecycleTemplate.version
    string    版本号
  searchServDefine.lifecycleTemplate.versionCode
    integer    业务版本内码
  searchServDefine.lifecycleTemplate.workingCopy
    boolean    是否已检出
  searchServDefine.lifecycleTemplate.workingState.alias
    string    -
  searchServDefine.lifecycleTemplate.workingState.cnName
    string    中文名称
  searchServDefine.lifecycleTemplate.workingState.code
    string    编码
  searchServDefine.lifecycleTemplate.workingState.enName
    string    英文名
  searchServDefine.master.className
    string    类名
  searchServDefine.master.createTime.date
    integer    -
  searchServDefine.master.createTime.day
    integer    -
  searchServDefine.master.createTime.hours
    integer    -
  searchServDefine.master.createTime.minutes
    integer    -
  searchServDefine.master.createTime.month
    integer    -
  searchServDefine.master.createTime.nanos
    integer    -
  searchServDefine.master.createTime.seconds
    integer    -
  searchServDefine.master.createTime.time
    integer    -
  searchServDefine.master.createTime.timezoneOffset
    integer    -
  searchServDefine.master.createTime.year
    integer    -
  searchServDefine.master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.master.id
    integer    ID
  searchServDefine.master.lastUpdateTime.date
    integer    -
  searchServDefine.master.lastUpdateTime.day
    integer    -
  searchServDefine.master.lastUpdateTime.hours
    integer    -
  searchServDefine.master.lastUpdateTime.minutes
    integer    -
  searchServDefine.master.lastUpdateTime.month
    integer    -
  searchServDefine.master.lastUpdateTime.nanos
    integer    -
  searchServDefine.master.lastUpdateTime.seconds
    integer    -
  searchServDefine.master.lastUpdateTime.time
    integer    -
  searchServDefine.master.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.master.lastUpdateTime.year
    integer    -
  searchServDefine.master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.master.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.master.rdmExtensionType
    string    扩展类型
  searchServDefine.master.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.master.servNumber
    string    服务编码
  searchServDefine.master.tenant.className
    string    类名
  searchServDefine.master.tenant.code
    string    租户编码
  searchServDefine.master.tenant.createTime.date
    integer    -
  searchServDefine.master.tenant.createTime.day
    integer    -
  searchServDefine.master.tenant.createTime.hours
    integer    -
  searchServDefine.master.tenant.createTime.minutes
    integer    -
  searchServDefine.master.tenant.createTime.month
    integer    -
  searchServDefine.master.tenant.createTime.nanos
    integer    -
  searchServDefine.master.tenant.createTime.seconds
    integer    -
  searchServDefine.master.tenant.createTime.time
    integer    -
  searchServDefine.master.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.master.tenant.createTime.year
    integer    -
  searchServDefine.master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.master.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.master.tenant.description
    string    描述
  searchServDefine.master.tenant.disableFlag
    boolean    失效标识
  searchServDefine.master.tenant.id
    integer    ID
  searchServDefine.master.tenant.kiaguid
    string    KIA密级
  searchServDefine.master.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.master.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.master.tenant.name
    string    名称
  searchServDefine.master.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.master.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.master.tenant.securityLevel
    string    安全密级
  searchServDefine.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.name
    string    名称
  searchServDefine.nameEn
    string    英文名称
  searchServDefine.needRefresh
    boolean    是否需要更新
  searchServDefine.owner
    string    服务拥有者
  searchServDefine.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.rdmExtensionType
    string    扩展类型
  searchServDefine.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.securityLevel
    string    安全密级
  searchServDefine.step
    integer    链路的第几步
  searchServDefine.tenant.className
    string    类名
  searchServDefine.tenant.code
    string    租户编码
  searchServDefine.tenant.createTime.date
    integer    -
  searchServDefine.tenant.createTime.day
    integer    -
  searchServDefine.tenant.createTime.hours
    integer    -
  searchServDefine.tenant.createTime.minutes
    integer    -
  searchServDefine.tenant.createTime.month
    integer    -
  searchServDefine.tenant.createTime.nanos
    integer    -
  searchServDefine.tenant.createTime.seconds
    integer    -
  searchServDefine.tenant.createTime.time
    integer    -
  searchServDefine.tenant.createTime.timezoneOffset
    integer    -
  searchServDefine.tenant.createTime.year
    integer    -
  searchServDefine.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.tenant.dataSource
    string    租户使用的数据源名称
  searchServDefine.tenant.description
    string    描述
  searchServDefine.tenant.disableFlag
    boolean    失效标识
  searchServDefine.tenant.id
    integer    ID
  searchServDefine.tenant.kiaguid
    string    KIA密级
  searchServDefine.tenant.lastUpdateTime.date
    integer    -
  searchServDefine.tenant.lastUpdateTime.day
    integer    -
  searchServDefine.tenant.lastUpdateTime.hours
    integer    -
  searchServDefine.tenant.lastUpdateTime.minutes
    integer    -
  searchServDefine.tenant.lastUpdateTime.month
    integer    -
  searchServDefine.tenant.lastUpdateTime.nanos
    integer    -
  searchServDefine.tenant.lastUpdateTime.seconds
    integer    -
  searchServDefine.tenant.lastUpdateTime.time
    integer    -
  searchServDefine.tenant.lastUpdateTime.timezoneOffset
    integer    -
  searchServDefine.tenant.lastUpdateTime.year
    integer    -
  searchServDefine.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  searchServDefine.tenant.name
    string    名称
  searchServDefine.tenant.rdmDeleteFlag
    integer    是否删除标识
  searchServDefine.tenant.rdmExtensionType
    string    扩展类型
  searchServDefine.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  searchServDefine.tenant.securityLevel
    string    安全密级
  searchServDefine.version
    string    版本号
  searchServDefine.versionCode
    integer    业务版本内码
  searchServDefine.workingCopy
    boolean    是否已检出
  searchServDefine.workingState.alias
    string    -
  searchServDefine.workingState.cnName
    string    中文名称
  searchServDefine.workingState.code
    string    编码
  searchServDefine.workingState.enName
    string    英文名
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
  "apicenterInfoId": "string",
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
  "loadDataSql": "string",
  "modifier": "string",
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "relationPath": "string",
  "scriptBody": "string",
  "searchServDefine": {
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
