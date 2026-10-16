# PatchDeleteExaDefinition

根据对象ID批量删除实例数据

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/EXADefinition/batchDelete`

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
  --params.ids.[N]
    optional    array<integer>    body    ID列表
```

## 请求示例

1. 执行 `hcloud IDT PatchDeleteExaDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchDeleteExaDefinition --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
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
hcloud IDT PatchDeleteExaDefinition --cli-profile=profileName --cli-jsonInput=request.json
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
  exaDefinitionList.[N].businessCode
    string    编码
  exaDefinitionList.[N].category
    string    属性分类
  exaDefinitionList.[N].className
    string    类名
  exaDefinitionList.[N].compose
    boolean    是否组合关系
  exaDefinitionList.[N].constraint
    string    属性约束集
  exaDefinitionList.[N].createTime.date
    integer    -
  exaDefinitionList.[N].createTime.day
    integer    -
  exaDefinitionList.[N].createTime.hours
    integer    -
  exaDefinitionList.[N].createTime.minutes
    integer    -
  exaDefinitionList.[N].createTime.month
    integer    -
  exaDefinitionList.[N].createTime.nanos
    integer    -
  exaDefinitionList.[N].createTime.seconds
    integer    -
  exaDefinitionList.[N].createTime.time
    integer    -
  exaDefinitionList.[N].createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].createTime.year
    integer    -
  exaDefinitionList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].description
    string    描述
  exaDefinitionList.[N].descriptionEn
    string    英文描述
  exaDefinitionList.[N].disableFlag
    boolean    失效标识
  exaDefinitionList.[N].enumDefaultValueNameEn
    string    枚举默认值的英文名称
  exaDefinitionList.[N].enumNameEn
    string    枚举类型的英文名称
  exaDefinitionList.[N].extendedInformation
    string    扩展信息
  exaDefinitionList.[N].id
    integer    ID
  exaDefinitionList.[N].kiaguid
    string    KIA密级
  exaDefinitionList.[N].lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.basicUnit
    boolean    基本单位
  exaDefinitionList.[N].measuringUnit.businessCode
    string    业务编码
  exaDefinitionList.[N].measuringUnit.className
    string    类名
  exaDefinitionList.[N].measuringUnit.conversionRate
    string    换算率
  exaDefinitionList.[N].measuringUnit.createTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.createTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.descriptionCn
    string    中文描述
  exaDefinitionList.[N].measuringUnit.descriptionEn
    string    英文描述
  exaDefinitionList.[N].measuringUnit.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].measuringUnit.disabledTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.disabledTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.enabledTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.expirationTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrMap
    object    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].className
    string    类名
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].createTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].id
    integer    ID
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].name
    string    名称
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.className
    string    类名
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.code
    string    租户编码
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.createTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.description
    string    描述
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.id
    integer    ID
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.name
    string    名称
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].type
    string    类型
  exaDefinitionList.[N].measuringUnit.extAttrs.[N].value
    object    值
  exaDefinitionList.[N].measuringUnit.id
    integer    ID
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.measuringUnitCode
    string    计量单位编码
  exaDefinitionList.[N].measuringUnit.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.name
    string    名称
  exaDefinitionList.[N].measuringUnit.nameEn
    string    英文名称
  exaDefinitionList.[N].measuringUnit.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].measuringUnit.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].measuringUnit.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].measuringUnit.tenant.className
    string    类名
  exaDefinitionList.[N].measuringUnit.tenant.code
    string    租户编码
  exaDefinitionList.[N].measuringUnit.tenant.createTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.createTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].measuringUnit.tenant.description
    string    描述
  exaDefinitionList.[N].measuringUnit.tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].measuringUnit.tenant.id
    integer    ID
  exaDefinitionList.[N].measuringUnit.tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].measuringUnit.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].measuringUnit.tenant.name
    string    名称
  exaDefinitionList.[N].measuringUnit.tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].measuringUnit.tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].measuringUnit.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].measuringUnit.tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].measuringUnit.unitSymbol
    string    单位符号
  exaDefinitionList.[N].measuringUnit.unitType.clazz
    string    类名称
  exaDefinitionList.[N].measuringUnit.unitType.id
    integer    ID
  exaDefinitionList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].name
    string    名称
  exaDefinitionList.[N].nameEn
    string    英文名称
  exaDefinitionList.[N].rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].referenceId
    integer    参考对象ID
  exaDefinitionList.[N].referenceNameEn
    string    参考对象英文名
  exaDefinitionList.[N].referenceType
    string    参考对象类型
  exaDefinitionList.[N].securityLevel
    string    安全密级
  exaDefinitionList.[N].selected
    boolean    已选择
  exaDefinitionList.[N].tagList.[N].className
    string    类名
  exaDefinitionList.[N].tagList.[N].createTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].createTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].description
    string    描述
  exaDefinitionList.[N].tagList.[N].group.className
    string    类名
  exaDefinitionList.[N].tagList.[N].group.color.alias
    string    -
  exaDefinitionList.[N].tagList.[N].group.color.cnName
    string    -
  exaDefinitionList.[N].tagList.[N].group.color.code
    string    -
  exaDefinitionList.[N].tagList.[N].group.color.enName
    string    -
  exaDefinitionList.[N].tagList.[N].group.createTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].group.createTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].group.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].group.description
    string    描述
  exaDefinitionList.[N].tagList.[N].group.fullPath
    string    用于存储当前节点全路径
  exaDefinitionList.[N].tagList.[N].group.id
    integer    ID
  exaDefinitionList.[N].tagList.[N].group.kiaguid
    string    KIA密级
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].group.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].group.leafFlag
    boolean    是否叶子节点
  exaDefinitionList.[N].tagList.[N].group.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].group.name
    string    名称
  exaDefinitionList.[N].tagList.[N].group.nameCn
    string    中文名称
  exaDefinitionList.[N].tagList.[N].group.nameEn
    string    英文名称
  exaDefinitionList.[N].tagList.[N].group.parentNode.clazz
    string    类名称
  exaDefinitionList.[N].tagList.[N].group.parentNode.id
    integer    ID
  exaDefinitionList.[N].tagList.[N].group.rawFullPath
    string    用于存储当前节点原始全路径
  exaDefinitionList.[N].tagList.[N].group.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].tagList.[N].group.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].tagList.[N].group.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].tagList.[N].group.rootNode.clazz
    string    类名称
  exaDefinitionList.[N].tagList.[N].group.rootNode.id
    integer    ID
  exaDefinitionList.[N].tagList.[N].group.securityLevel
    string    安全密级
  exaDefinitionList.[N].tagList.[N].group.tenant.className
    string    类名
  exaDefinitionList.[N].tagList.[N].group.tenant.code
    string    租户编码
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.createTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].group.tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].tagList.[N].group.tenant.description
    string    描述
  exaDefinitionList.[N].tagList.[N].group.tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].tagList.[N].group.tenant.id
    integer    ID
  exaDefinitionList.[N].tagList.[N].group.tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].group.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].group.tenant.name
    string    名称
  exaDefinitionList.[N].tagList.[N].group.tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].tagList.[N].group.tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].tagList.[N].group.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].tagList.[N].group.tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].tagList.[N].id
    integer    ID
  exaDefinitionList.[N].tagList.[N].kiaguid
    string    KIA密级
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].name
    string    名称
  exaDefinitionList.[N].tagList.[N].nameCn
    string    中文名称
  exaDefinitionList.[N].tagList.[N].nameEn
    string    英文名称
  exaDefinitionList.[N].tagList.[N].rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].tagList.[N].rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].tagList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].tagList.[N].securityLevel
    string    安全密级
  exaDefinitionList.[N].tagList.[N].tenant.className
    string    类名
  exaDefinitionList.[N].tagList.[N].tenant.code
    string    租户编码
  exaDefinitionList.[N].tagList.[N].tenant.createTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.createTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].tagList.[N].tenant.description
    string    描述
  exaDefinitionList.[N].tagList.[N].tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].tagList.[N].tenant.id
    integer    ID
  exaDefinitionList.[N].tagList.[N].tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].tagList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tagList.[N].tenant.name
    string    名称
  exaDefinitionList.[N].tagList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].tagList.[N].tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].tagList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].tagList.[N].tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].tagList.[N].type.alias
    string    -
  exaDefinitionList.[N].tagList.[N].type.cnName
    string    -
  exaDefinitionList.[N].tagList.[N].type.code
    string    -
  exaDefinitionList.[N].tagList.[N].type.enName
    string    -
  exaDefinitionList.[N].tenant.className
    string    类名
  exaDefinitionList.[N].tenant.code
    string    租户编码
  exaDefinitionList.[N].tenant.createTime.date
    integer    -
  exaDefinitionList.[N].tenant.createTime.day
    integer    -
  exaDefinitionList.[N].tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].tenant.createTime.month
    integer    -
  exaDefinitionList.[N].tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].tenant.createTime.time
    integer    -
  exaDefinitionList.[N].tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tenant.createTime.year
    integer    -
  exaDefinitionList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].tenant.description
    string    描述
  exaDefinitionList.[N].tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].tenant.id
    integer    ID
  exaDefinitionList.[N].tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].tenant.name
    string    名称
  exaDefinitionList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].type
    string    属性类型
  exaDefinitionList.[N].unitType.businessCode
    string    业务编码
  exaDefinitionList.[N].unitType.className
    string    类名
  exaDefinitionList.[N].unitType.createTime.date
    integer    -
  exaDefinitionList.[N].unitType.createTime.day
    integer    -
  exaDefinitionList.[N].unitType.createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.createTime.month
    integer    -
  exaDefinitionList.[N].unitType.createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.createTime.time
    integer    -
  exaDefinitionList.[N].unitType.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.createTime.year
    integer    -
  exaDefinitionList.[N].unitType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.descriptionCn
    string    中文描述
  exaDefinitionList.[N].unitType.descriptionEn
    string    英文描述
  exaDefinitionList.[N].unitType.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].unitType.disabledTime.date
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.day
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.hours
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.month
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.time
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.disabledTime.year
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.date
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.day
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.hours
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.month
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.time
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.enabledTime.year
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.date
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.day
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.hours
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.month
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.time
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.expirationTime.year
    integer    -
  exaDefinitionList.[N].unitType.extAttrMap
    object    -
  exaDefinitionList.[N].unitType.extAttrs.[N].className
    string    类名
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.date
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.day
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.month
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.time
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].createTime.year
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.extAttrs.[N].id
    integer    ID
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.extAttrs.[N].name
    string    名称
  exaDefinitionList.[N].unitType.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.extAttrs.[N].rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.className
    string    类名
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.code
    string    租户编码
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.date
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.day
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.month
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.time
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.createTime.year
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.description
    string    描述
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.id
    integer    ID
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.name
    string    名称
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.extAttrs.[N].tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].unitType.extAttrs.[N].type
    string    类型
  exaDefinitionList.[N].unitType.extAttrs.[N].value
    object    值
  exaDefinitionList.[N].unitType.id
    integer    ID
  exaDefinitionList.[N].unitType.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].basicUnit
    boolean    基本单位
  exaDefinitionList.[N].unitType.measuringUnitList.[N].businessCode
    string    业务编码
  exaDefinitionList.[N].unitType.measuringUnitList.[N].className
    string    类名
  exaDefinitionList.[N].unitType.measuringUnitList.[N].conversionRate
    string    换算率
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].createTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].descriptionCn
    string    中文描述
  exaDefinitionList.[N].unitType.measuringUnitList.[N].descriptionEn
    string    英文描述
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disableFlag
    boolean    失效标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].disabledTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].enabledTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].expirationTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrMap
    object    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].className
    string    类名
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].name
    string    名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].type
    string    类型
  exaDefinitionList.[N].unitType.measuringUnitList.[N].extAttrs.[N].value
    object    值
  exaDefinitionList.[N].unitType.measuringUnitList.[N].id
    integer    ID
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  exaDefinitionList.[N].unitType.measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].name
    string    名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].nameEn
    string    英文名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.className
    string    类名
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.code
    string    租户编码
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.createTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.description
    string    描述
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.id
    integer    ID
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.name
    string    名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].unitType.measuringUnitList.[N].unitSymbol
    string    单位符号
  exaDefinitionList.[N].unitType.measuringUnitList.[N].unitType.clazz
    string    类名称
  exaDefinitionList.[N].unitType.measuringUnitList.[N].unitType.id
    integer    ID
  exaDefinitionList.[N].unitType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.name
    string    名称
  exaDefinitionList.[N].unitType.nameEn
    string    英文名称
  exaDefinitionList.[N].unitType.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.tenant.className
    string    类名
  exaDefinitionList.[N].unitType.tenant.code
    string    租户编码
  exaDefinitionList.[N].unitType.tenant.createTime.date
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.day
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.hours
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.month
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.time
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.tenant.createTime.year
    integer    -
  exaDefinitionList.[N].unitType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.tenant.dataSource
    string    租户使用的数据源名称
  exaDefinitionList.[N].unitType.tenant.description
    string    描述
  exaDefinitionList.[N].unitType.tenant.disableFlag
    boolean    失效标识
  exaDefinitionList.[N].unitType.tenant.id
    integer    ID
  exaDefinitionList.[N].unitType.tenant.kiaguid
    string    KIA密级
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.date
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.day
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.hours
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.minutes
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.month
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.nanos
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.seconds
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.time
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  exaDefinitionList.[N].unitType.tenant.lastUpdateTime.year
    integer    -
  exaDefinitionList.[N].unitType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  exaDefinitionList.[N].unitType.tenant.name
    string    名称
  exaDefinitionList.[N].unitType.tenant.rdmDeleteFlag
    integer    是否删除标识
  exaDefinitionList.[N].unitType.tenant.rdmExtensionType
    string    扩展类型
  exaDefinitionList.[N].unitType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  exaDefinitionList.[N].unitType.tenant.securityLevel
    string    安全密级
  exaDefinitionList.[N].unitType.unitGbFlag
    boolean    是否国标单位
  exaDefinitionList.[N].unitType.unitTypeCode
    string    单位分类编码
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
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  state
    integer    执行delete返回的结果，-1表示存在引用，删除失败，其他值为dao执行影响行数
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
  "exaDefinitionList": [
    {
      "businessCode": "string",
      "category": "string",
      "className": "string",
      "compose": true,
      "constraint": "string",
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
      "enumDefaultValueNameEn": "string",
      "enumNameEn": "string",
      "extendedInformation": "string",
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
      "measuringUnit": {
        "basicUnit": true,
        "businessCode": "string",
        "className": "string",
        "conversionRate": "string",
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
        "descriptionCn": "string",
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
        "expirationTime": {
          "date": 0,
          "day": 0,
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
        "measuringUnitCode": "string",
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
        },
        "unitSymbol": "string",
        "unitType": {
          "clazz": "string",
          "id": 0
        }
      },
      "modifier": "string",
      "name": "string",
      "nameEn": "string",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "referenceId": 0,
      "referenceNameEn": "string",
      "referenceType": "string",
      "securityLevel": "string",
      "selected": true,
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
      "type": "string",
      "unitType": {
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
        "descriptionCn": "string",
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
        "expirationTime": {
          "date": 0,
          "day": 0,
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
        "measuringUnitList": [
          {
            "basicUnit": true,
            "businessCode": "string",
            "className": "string",
            "conversionRate": "string",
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
            "descriptionCn": "string",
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
            "expirationTime": {
              "date": 0,
              "day": 0,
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
            "measuringUnitCode": "string",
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
            },
            "unitSymbol": "string",
            "unitType": {
              "clazz": "string",
              "id": 0
            }
          }
        ],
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
        },
        "unitGbFlag": true,
        "unitTypeCode": "string"
      }
    }
  ],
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
  "state": 0,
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
