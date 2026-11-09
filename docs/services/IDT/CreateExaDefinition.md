# CreateExaDefinition

根据对象入参创建实例数据

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/EXADefinition/create`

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
  --params.businessCode
    optional    string    body    编码
  --params.category
    optional    string    body    属性分类
  --params.compose
    optional    boolean    body    是否组合关系
  --params.constraint
    optional    string    body    属性约束集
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
    optional    string    body    创建者
  --params.description
    optional    string    body    注释
  --params.descriptionEn
    optional    string    body    英文描述
  --params.disableFlag
    optional    boolean    body    失效标识
  --params.enumDefaultValueNameEn
    optional    string    body    枚举默认值的英文名称
  --params.enumNameEn
    optional    string    body    枚举类型的英文名称
  --params.extendedInformation
    optional    string    body    扩展信息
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
  --params.measuringUnit.clazz
    optional    string    body    类名称
  --params.measuringUnit.id
    optional    integer    body    ID
  --params.modifier
    optional    string    body    修改人
  --params.name
    optional    string    body    名称
  --params.nameEn
    optional    string    body    英文名称
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.referenceId
    optional    integer    body    参考对象ID
  --params.referenceNameEn
    optional    string    body    参考对象英文名
  --params.referenceType
    optional    string    body    参考对象类型
  --params.securityLevel
    optional    string    body    安全级别
  --params.tagIds.[N]
    optional    array<string>    body    标签id列表
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
  --params.type
    optional    string    body    属性类型
  --params.unitType.clazz
    optional    string    body    类名称
  --params.unitType.id
    optional    integer    body    ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT CreateExaDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateExaDefinition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "businessCode": "string",
      "category": "string",
      "compose": true,
      "constraint": "string",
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
      "enumDefaultValueNameEn": "string",
      "enumNameEn": "string",
      "extendedInformation": "string",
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
      "measuringUnit": {
        "clazz": "string",
        "id": 0
      },
      "modifier": "string",
      "name": "string",
      "nameEn": "string",
      "rdmExtensionType": "string",
      "referenceId": 0,
      "referenceNameEn": "string",
      "referenceType": "string",
      "securityLevel": "string",
      "tagIds": [
        {}
      ],
      "tenant": {
        "clazz": "string",
        "id": 0
      },
      "type": "string",
      "unitType": {
        "clazz": "string",
        "id": 0
      }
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
hcloud IDT CreateExaDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  businessCode
    string    编码
  category
    string    属性分类
  className
    string    类名
  compose
    boolean    是否组合关系
  constraint
    string    属性约束集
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
  enumDefaultValueNameEn
    string    枚举默认值的英文名称
  enumNameEn
    string    枚举类型的英文名称
  extendedInformation
    string    扩展信息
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
  measuringUnit.basicUnit
    boolean    基本单位
  measuringUnit.businessCode
    string    业务编码
  measuringUnit.className
    string    类名
  measuringUnit.conversionRate
    string    换算率
  measuringUnit.createTime.date
    integer    -
  measuringUnit.createTime.day
    integer    -
  measuringUnit.createTime.hours
    integer    -
  measuringUnit.createTime.minutes
    integer    -
  measuringUnit.createTime.month
    integer    -
  measuringUnit.createTime.nanos
    integer    -
  measuringUnit.createTime.seconds
    integer    -
  measuringUnit.createTime.time
    integer    -
  measuringUnit.createTime.timezoneOffset
    integer    -
  measuringUnit.createTime.year
    integer    -
  measuringUnit.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.descriptionCn
    string    中文描述
  measuringUnit.descriptionEn
    string    英文描述
  measuringUnit.disableFlag
    boolean    失效标识
  measuringUnit.disabledTime.date
    integer    -
  measuringUnit.disabledTime.day
    integer    -
  measuringUnit.disabledTime.hours
    integer    -
  measuringUnit.disabledTime.minutes
    integer    -
  measuringUnit.disabledTime.month
    integer    -
  measuringUnit.disabledTime.nanos
    integer    -
  measuringUnit.disabledTime.seconds
    integer    -
  measuringUnit.disabledTime.time
    integer    -
  measuringUnit.disabledTime.timezoneOffset
    integer    -
  measuringUnit.disabledTime.year
    integer    -
  measuringUnit.enabledTime.date
    integer    -
  measuringUnit.enabledTime.day
    integer    -
  measuringUnit.enabledTime.hours
    integer    -
  measuringUnit.enabledTime.minutes
    integer    -
  measuringUnit.enabledTime.month
    integer    -
  measuringUnit.enabledTime.nanos
    integer    -
  measuringUnit.enabledTime.seconds
    integer    -
  measuringUnit.enabledTime.time
    integer    -
  measuringUnit.enabledTime.timezoneOffset
    integer    -
  measuringUnit.enabledTime.year
    integer    -
  measuringUnit.expirationTime.date
    integer    -
  measuringUnit.expirationTime.day
    integer    -
  measuringUnit.expirationTime.hours
    integer    -
  measuringUnit.expirationTime.minutes
    integer    -
  measuringUnit.expirationTime.month
    integer    -
  measuringUnit.expirationTime.nanos
    integer    -
  measuringUnit.expirationTime.seconds
    integer    -
  measuringUnit.expirationTime.time
    integer    -
  measuringUnit.expirationTime.timezoneOffset
    integer    -
  measuringUnit.expirationTime.year
    integer    -
  measuringUnit.extAttrMap
    object    -
  measuringUnit.extAttrs.[N].className
    string    类名
  measuringUnit.extAttrs.[N].createTime.date
    integer    -
  measuringUnit.extAttrs.[N].createTime.day
    integer    -
  measuringUnit.extAttrs.[N].createTime.hours
    integer    -
  measuringUnit.extAttrs.[N].createTime.minutes
    integer    -
  measuringUnit.extAttrs.[N].createTime.month
    integer    -
  measuringUnit.extAttrs.[N].createTime.nanos
    integer    -
  measuringUnit.extAttrs.[N].createTime.seconds
    integer    -
  measuringUnit.extAttrs.[N].createTime.time
    integer    -
  measuringUnit.extAttrs.[N].createTime.timezoneOffset
    integer    -
  measuringUnit.extAttrs.[N].createTime.year
    integer    -
  measuringUnit.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.extAttrs.[N].id
    integer    ID
  measuringUnit.extAttrs.[N].lastUpdateTime.date
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.day
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.hours
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.month
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.time
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  measuringUnit.extAttrs.[N].lastUpdateTime.year
    integer    -
  measuringUnit.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.extAttrs.[N].name
    string    名称
  measuringUnit.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  measuringUnit.extAttrs.[N].rdmExtensionType
    string    扩展类型
  measuringUnit.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnit.extAttrs.[N].tenant.className
    string    类名
  measuringUnit.extAttrs.[N].tenant.code
    string    租户编码
  measuringUnit.extAttrs.[N].tenant.createTime.date
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.day
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.hours
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.minutes
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.month
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.nanos
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.seconds
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.time
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  measuringUnit.extAttrs.[N].tenant.createTime.year
    integer    -
  measuringUnit.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  measuringUnit.extAttrs.[N].tenant.description
    string    描述
  measuringUnit.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  measuringUnit.extAttrs.[N].tenant.id
    integer    ID
  measuringUnit.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  measuringUnit.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  measuringUnit.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.extAttrs.[N].tenant.name
    string    名称
  measuringUnit.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  measuringUnit.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  measuringUnit.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnit.extAttrs.[N].tenant.securityLevel
    string    安全密级
  measuringUnit.extAttrs.[N].type
    string    类型
  measuringUnit.extAttrs.[N].value
    object    值
  measuringUnit.id
    integer    ID
  measuringUnit.lastUpdateTime.date
    integer    -
  measuringUnit.lastUpdateTime.day
    integer    -
  measuringUnit.lastUpdateTime.hours
    integer    -
  measuringUnit.lastUpdateTime.minutes
    integer    -
  measuringUnit.lastUpdateTime.month
    integer    -
  measuringUnit.lastUpdateTime.nanos
    integer    -
  measuringUnit.lastUpdateTime.seconds
    integer    -
  measuringUnit.lastUpdateTime.time
    integer    -
  measuringUnit.lastUpdateTime.timezoneOffset
    integer    -
  measuringUnit.lastUpdateTime.year
    integer    -
  measuringUnit.measuringUnitCode
    string    计量单位编码
  measuringUnit.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.name
    string    名称
  measuringUnit.nameEn
    string    英文名称
  measuringUnit.rdmDeleteFlag
    integer    是否删除标识
  measuringUnit.rdmExtensionType
    string    扩展类型
  measuringUnit.rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnit.tenant.className
    string    类名
  measuringUnit.tenant.code
    string    租户编码
  measuringUnit.tenant.createTime.date
    integer    -
  measuringUnit.tenant.createTime.day
    integer    -
  measuringUnit.tenant.createTime.hours
    integer    -
  measuringUnit.tenant.createTime.minutes
    integer    -
  measuringUnit.tenant.createTime.month
    integer    -
  measuringUnit.tenant.createTime.nanos
    integer    -
  measuringUnit.tenant.createTime.seconds
    integer    -
  measuringUnit.tenant.createTime.time
    integer    -
  measuringUnit.tenant.createTime.timezoneOffset
    integer    -
  measuringUnit.tenant.createTime.year
    integer    -
  measuringUnit.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.tenant.dataSource
    string    租户使用的数据源名称
  measuringUnit.tenant.description
    string    描述
  measuringUnit.tenant.disableFlag
    boolean    失效标识
  measuringUnit.tenant.id
    integer    ID
  measuringUnit.tenant.kiaguid
    string    KIA密级
  measuringUnit.tenant.lastUpdateTime.date
    integer    -
  measuringUnit.tenant.lastUpdateTime.day
    integer    -
  measuringUnit.tenant.lastUpdateTime.hours
    integer    -
  measuringUnit.tenant.lastUpdateTime.minutes
    integer    -
  measuringUnit.tenant.lastUpdateTime.month
    integer    -
  measuringUnit.tenant.lastUpdateTime.nanos
    integer    -
  measuringUnit.tenant.lastUpdateTime.seconds
    integer    -
  measuringUnit.tenant.lastUpdateTime.time
    integer    -
  measuringUnit.tenant.lastUpdateTime.timezoneOffset
    integer    -
  measuringUnit.tenant.lastUpdateTime.year
    integer    -
  measuringUnit.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  measuringUnit.tenant.name
    string    名称
  measuringUnit.tenant.rdmDeleteFlag
    integer    是否删除标识
  measuringUnit.tenant.rdmExtensionType
    string    扩展类型
  measuringUnit.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  measuringUnit.tenant.securityLevel
    string    安全密级
  measuringUnit.unitSymbol
    string    单位符号
  measuringUnit.unitType.clazz
    string    类名称
  measuringUnit.unitType.id
    integer    ID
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
  referenceId
    integer    参考对象ID
  referenceNameEn
    string    参考对象英文名
  referenceType
    string    参考对象类型
  securityLevel
    string    安全密级
  selected
    boolean    已选择
  tagList.[N].className
    string    类名
  tagList.[N].createTime.date
    integer    -
  tagList.[N].createTime.day
    integer    -
  tagList.[N].createTime.hours
    integer    -
  tagList.[N].createTime.minutes
    integer    -
  tagList.[N].createTime.month
    integer    -
  tagList.[N].createTime.nanos
    integer    -
  tagList.[N].createTime.seconds
    integer    -
  tagList.[N].createTime.time
    integer    -
  tagList.[N].createTime.timezoneOffset
    integer    -
  tagList.[N].createTime.year
    integer    -
  tagList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].description
    string    描述
  tagList.[N].group.className
    string    类名
  tagList.[N].group.color.alias
    string    -
  tagList.[N].group.color.cnName
    string    -
  tagList.[N].group.color.code
    string    -
  tagList.[N].group.color.enName
    string    -
  tagList.[N].group.createTime.date
    integer    -
  tagList.[N].group.createTime.day
    integer    -
  tagList.[N].group.createTime.hours
    integer    -
  tagList.[N].group.createTime.minutes
    integer    -
  tagList.[N].group.createTime.month
    integer    -
  tagList.[N].group.createTime.nanos
    integer    -
  tagList.[N].group.createTime.seconds
    integer    -
  tagList.[N].group.createTime.time
    integer    -
  tagList.[N].group.createTime.timezoneOffset
    integer    -
  tagList.[N].group.createTime.year
    integer    -
  tagList.[N].group.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].group.description
    string    描述
  tagList.[N].group.fullPath
    string    用于存储当前节点全路径
  tagList.[N].group.id
    integer    ID
  tagList.[N].group.kiaguid
    string    KIA密级
  tagList.[N].group.lastUpdateTime.date
    integer    -
  tagList.[N].group.lastUpdateTime.day
    integer    -
  tagList.[N].group.lastUpdateTime.hours
    integer    -
  tagList.[N].group.lastUpdateTime.minutes
    integer    -
  tagList.[N].group.lastUpdateTime.month
    integer    -
  tagList.[N].group.lastUpdateTime.nanos
    integer    -
  tagList.[N].group.lastUpdateTime.seconds
    integer    -
  tagList.[N].group.lastUpdateTime.time
    integer    -
  tagList.[N].group.lastUpdateTime.timezoneOffset
    integer    -
  tagList.[N].group.lastUpdateTime.year
    integer    -
  tagList.[N].group.leafFlag
    boolean    是否叶子节点
  tagList.[N].group.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].group.name
    string    名称
  tagList.[N].group.nameCn
    string    中文名称
  tagList.[N].group.nameEn
    string    英文名称
  tagList.[N].group.parentNode.clazz
    string    类名称
  tagList.[N].group.parentNode.id
    integer    ID
  tagList.[N].group.rawFullPath
    string    用于存储当前节点原始全路径
  tagList.[N].group.rdmDeleteFlag
    integer    是否删除标识
  tagList.[N].group.rdmExtensionType
    string    扩展类型
  tagList.[N].group.rdmVersion
    integer    系统版本，用于存储MONGO
  tagList.[N].group.rootNode.clazz
    string    类名称
  tagList.[N].group.rootNode.id
    integer    ID
  tagList.[N].group.securityLevel
    string    安全密级
  tagList.[N].group.tenant.className
    string    类名
  tagList.[N].group.tenant.code
    string    租户编码
  tagList.[N].group.tenant.createTime.date
    integer    -
  tagList.[N].group.tenant.createTime.day
    integer    -
  tagList.[N].group.tenant.createTime.hours
    integer    -
  tagList.[N].group.tenant.createTime.minutes
    integer    -
  tagList.[N].group.tenant.createTime.month
    integer    -
  tagList.[N].group.tenant.createTime.nanos
    integer    -
  tagList.[N].group.tenant.createTime.seconds
    integer    -
  tagList.[N].group.tenant.createTime.time
    integer    -
  tagList.[N].group.tenant.createTime.timezoneOffset
    integer    -
  tagList.[N].group.tenant.createTime.year
    integer    -
  tagList.[N].group.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].group.tenant.dataSource
    string    租户使用的数据源名称
  tagList.[N].group.tenant.description
    string    描述
  tagList.[N].group.tenant.disableFlag
    boolean    失效标识
  tagList.[N].group.tenant.id
    integer    ID
  tagList.[N].group.tenant.kiaguid
    string    KIA密级
  tagList.[N].group.tenant.lastUpdateTime.date
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.day
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.hours
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.minutes
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.month
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.nanos
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.seconds
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.time
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.timezoneOffset
    integer    -
  tagList.[N].group.tenant.lastUpdateTime.year
    integer    -
  tagList.[N].group.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].group.tenant.name
    string    名称
  tagList.[N].group.tenant.rdmDeleteFlag
    integer    是否删除标识
  tagList.[N].group.tenant.rdmExtensionType
    string    扩展类型
  tagList.[N].group.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  tagList.[N].group.tenant.securityLevel
    string    安全密级
  tagList.[N].id
    integer    ID
  tagList.[N].kiaguid
    string    KIA密级
  tagList.[N].lastUpdateTime.date
    integer    -
  tagList.[N].lastUpdateTime.day
    integer    -
  tagList.[N].lastUpdateTime.hours
    integer    -
  tagList.[N].lastUpdateTime.minutes
    integer    -
  tagList.[N].lastUpdateTime.month
    integer    -
  tagList.[N].lastUpdateTime.nanos
    integer    -
  tagList.[N].lastUpdateTime.seconds
    integer    -
  tagList.[N].lastUpdateTime.time
    integer    -
  tagList.[N].lastUpdateTime.timezoneOffset
    integer    -
  tagList.[N].lastUpdateTime.year
    integer    -
  tagList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].name
    string    名称
  tagList.[N].nameCn
    string    中文名称
  tagList.[N].nameEn
    string    英文名称
  tagList.[N].rdmDeleteFlag
    integer    是否删除标识
  tagList.[N].rdmExtensionType
    string    扩展类型
  tagList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  tagList.[N].securityLevel
    string    安全密级
  tagList.[N].tenant.className
    string    类名
  tagList.[N].tenant.code
    string    租户编码
  tagList.[N].tenant.createTime.date
    integer    -
  tagList.[N].tenant.createTime.day
    integer    -
  tagList.[N].tenant.createTime.hours
    integer    -
  tagList.[N].tenant.createTime.minutes
    integer    -
  tagList.[N].tenant.createTime.month
    integer    -
  tagList.[N].tenant.createTime.nanos
    integer    -
  tagList.[N].tenant.createTime.seconds
    integer    -
  tagList.[N].tenant.createTime.time
    integer    -
  tagList.[N].tenant.createTime.timezoneOffset
    integer    -
  tagList.[N].tenant.createTime.year
    integer    -
  tagList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].tenant.dataSource
    string    租户使用的数据源名称
  tagList.[N].tenant.description
    string    描述
  tagList.[N].tenant.disableFlag
    boolean    失效标识
  tagList.[N].tenant.id
    integer    ID
  tagList.[N].tenant.kiaguid
    string    KIA密级
  tagList.[N].tenant.lastUpdateTime.date
    integer    -
  tagList.[N].tenant.lastUpdateTime.day
    integer    -
  tagList.[N].tenant.lastUpdateTime.hours
    integer    -
  tagList.[N].tenant.lastUpdateTime.minutes
    integer    -
  tagList.[N].tenant.lastUpdateTime.month
    integer    -
  tagList.[N].tenant.lastUpdateTime.nanos
    integer    -
  tagList.[N].tenant.lastUpdateTime.seconds
    integer    -
  tagList.[N].tenant.lastUpdateTime.time
    integer    -
  tagList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  tagList.[N].tenant.lastUpdateTime.year
    integer    -
  tagList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  tagList.[N].tenant.name
    string    名称
  tagList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  tagList.[N].tenant.rdmExtensionType
    string    扩展类型
  tagList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  tagList.[N].tenant.securityLevel
    string    安全密级
  tagList.[N].type.alias
    string    -
  tagList.[N].type.cnName
    string    -
  tagList.[N].type.code
    string    -
  tagList.[N].type.enName
    string    -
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
  type
    string    属性类型
  unitType.businessCode
    string    业务编码
  unitType.className
    string    类名
  unitType.createTime.date
    integer    -
  unitType.createTime.day
    integer    -
  unitType.createTime.hours
    integer    -
  unitType.createTime.minutes
    integer    -
  unitType.createTime.month
    integer    -
  unitType.createTime.nanos
    integer    -
  unitType.createTime.seconds
    integer    -
  unitType.createTime.time
    integer    -
  unitType.createTime.timezoneOffset
    integer    -
  unitType.createTime.year
    integer    -
  unitType.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.descriptionCn
    string    中文描述
  unitType.descriptionEn
    string    英文描述
  unitType.disableFlag
    boolean    失效标识
  unitType.disabledTime.date
    integer    -
  unitType.disabledTime.day
    integer    -
  unitType.disabledTime.hours
    integer    -
  unitType.disabledTime.minutes
    integer    -
  unitType.disabledTime.month
    integer    -
  unitType.disabledTime.nanos
    integer    -
  unitType.disabledTime.seconds
    integer    -
  unitType.disabledTime.time
    integer    -
  unitType.disabledTime.timezoneOffset
    integer    -
  unitType.disabledTime.year
    integer    -
  unitType.enabledTime.date
    integer    -
  unitType.enabledTime.day
    integer    -
  unitType.enabledTime.hours
    integer    -
  unitType.enabledTime.minutes
    integer    -
  unitType.enabledTime.month
    integer    -
  unitType.enabledTime.nanos
    integer    -
  unitType.enabledTime.seconds
    integer    -
  unitType.enabledTime.time
    integer    -
  unitType.enabledTime.timezoneOffset
    integer    -
  unitType.enabledTime.year
    integer    -
  unitType.expirationTime.date
    integer    -
  unitType.expirationTime.day
    integer    -
  unitType.expirationTime.hours
    integer    -
  unitType.expirationTime.minutes
    integer    -
  unitType.expirationTime.month
    integer    -
  unitType.expirationTime.nanos
    integer    -
  unitType.expirationTime.seconds
    integer    -
  unitType.expirationTime.time
    integer    -
  unitType.expirationTime.timezoneOffset
    integer    -
  unitType.expirationTime.year
    integer    -
  unitType.extAttrMap
    object    -
  unitType.extAttrs.[N].className
    string    类名
  unitType.extAttrs.[N].createTime.date
    integer    -
  unitType.extAttrs.[N].createTime.day
    integer    -
  unitType.extAttrs.[N].createTime.hours
    integer    -
  unitType.extAttrs.[N].createTime.minutes
    integer    -
  unitType.extAttrs.[N].createTime.month
    integer    -
  unitType.extAttrs.[N].createTime.nanos
    integer    -
  unitType.extAttrs.[N].createTime.seconds
    integer    -
  unitType.extAttrs.[N].createTime.time
    integer    -
  unitType.extAttrs.[N].createTime.timezoneOffset
    integer    -
  unitType.extAttrs.[N].createTime.year
    integer    -
  unitType.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.extAttrs.[N].id
    integer    ID
  unitType.extAttrs.[N].lastUpdateTime.date
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.day
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.hours
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.month
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.time
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  unitType.extAttrs.[N].lastUpdateTime.year
    integer    -
  unitType.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.extAttrs.[N].name
    string    名称
  unitType.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  unitType.extAttrs.[N].rdmExtensionType
    string    扩展类型
  unitType.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.extAttrs.[N].tenant.className
    string    类名
  unitType.extAttrs.[N].tenant.code
    string    租户编码
  unitType.extAttrs.[N].tenant.createTime.date
    integer    -
  unitType.extAttrs.[N].tenant.createTime.day
    integer    -
  unitType.extAttrs.[N].tenant.createTime.hours
    integer    -
  unitType.extAttrs.[N].tenant.createTime.minutes
    integer    -
  unitType.extAttrs.[N].tenant.createTime.month
    integer    -
  unitType.extAttrs.[N].tenant.createTime.nanos
    integer    -
  unitType.extAttrs.[N].tenant.createTime.seconds
    integer    -
  unitType.extAttrs.[N].tenant.createTime.time
    integer    -
  unitType.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  unitType.extAttrs.[N].tenant.createTime.year
    integer    -
  unitType.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  unitType.extAttrs.[N].tenant.description
    string    描述
  unitType.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  unitType.extAttrs.[N].tenant.id
    integer    ID
  unitType.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  unitType.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  unitType.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  unitType.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.extAttrs.[N].tenant.name
    string    名称
  unitType.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  unitType.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  unitType.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.extAttrs.[N].tenant.securityLevel
    string    安全密级
  unitType.extAttrs.[N].type
    string    类型
  unitType.extAttrs.[N].value
    object    值
  unitType.id
    integer    ID
  unitType.lastUpdateTime.date
    integer    -
  unitType.lastUpdateTime.day
    integer    -
  unitType.lastUpdateTime.hours
    integer    -
  unitType.lastUpdateTime.minutes
    integer    -
  unitType.lastUpdateTime.month
    integer    -
  unitType.lastUpdateTime.nanos
    integer    -
  unitType.lastUpdateTime.seconds
    integer    -
  unitType.lastUpdateTime.time
    integer    -
  unitType.lastUpdateTime.timezoneOffset
    integer    -
  unitType.lastUpdateTime.year
    integer    -
  unitType.measuringUnitList.[N].basicUnit
    boolean    基本单位
  unitType.measuringUnitList.[N].businessCode
    string    业务编码
  unitType.measuringUnitList.[N].className
    string    类名
  unitType.measuringUnitList.[N].conversionRate
    string    换算率
  unitType.measuringUnitList.[N].createTime.date
    integer    -
  unitType.measuringUnitList.[N].createTime.day
    integer    -
  unitType.measuringUnitList.[N].createTime.hours
    integer    -
  unitType.measuringUnitList.[N].createTime.minutes
    integer    -
  unitType.measuringUnitList.[N].createTime.month
    integer    -
  unitType.measuringUnitList.[N].createTime.nanos
    integer    -
  unitType.measuringUnitList.[N].createTime.seconds
    integer    -
  unitType.measuringUnitList.[N].createTime.time
    integer    -
  unitType.measuringUnitList.[N].createTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].createTime.year
    integer    -
  unitType.measuringUnitList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].descriptionCn
    string    中文描述
  unitType.measuringUnitList.[N].descriptionEn
    string    英文描述
  unitType.measuringUnitList.[N].disableFlag
    boolean    失效标识
  unitType.measuringUnitList.[N].disabledTime.date
    integer    -
  unitType.measuringUnitList.[N].disabledTime.day
    integer    -
  unitType.measuringUnitList.[N].disabledTime.hours
    integer    -
  unitType.measuringUnitList.[N].disabledTime.minutes
    integer    -
  unitType.measuringUnitList.[N].disabledTime.month
    integer    -
  unitType.measuringUnitList.[N].disabledTime.nanos
    integer    -
  unitType.measuringUnitList.[N].disabledTime.seconds
    integer    -
  unitType.measuringUnitList.[N].disabledTime.time
    integer    -
  unitType.measuringUnitList.[N].disabledTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].disabledTime.year
    integer    -
  unitType.measuringUnitList.[N].enabledTime.date
    integer    -
  unitType.measuringUnitList.[N].enabledTime.day
    integer    -
  unitType.measuringUnitList.[N].enabledTime.hours
    integer    -
  unitType.measuringUnitList.[N].enabledTime.minutes
    integer    -
  unitType.measuringUnitList.[N].enabledTime.month
    integer    -
  unitType.measuringUnitList.[N].enabledTime.nanos
    integer    -
  unitType.measuringUnitList.[N].enabledTime.seconds
    integer    -
  unitType.measuringUnitList.[N].enabledTime.time
    integer    -
  unitType.measuringUnitList.[N].enabledTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].enabledTime.year
    integer    -
  unitType.measuringUnitList.[N].expirationTime.date
    integer    -
  unitType.measuringUnitList.[N].expirationTime.day
    integer    -
  unitType.measuringUnitList.[N].expirationTime.hours
    integer    -
  unitType.measuringUnitList.[N].expirationTime.minutes
    integer    -
  unitType.measuringUnitList.[N].expirationTime.month
    integer    -
  unitType.measuringUnitList.[N].expirationTime.nanos
    integer    -
  unitType.measuringUnitList.[N].expirationTime.seconds
    integer    -
  unitType.measuringUnitList.[N].expirationTime.time
    integer    -
  unitType.measuringUnitList.[N].expirationTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].expirationTime.year
    integer    -
  unitType.measuringUnitList.[N].extAttrMap
    object    -
  unitType.measuringUnitList.[N].extAttrs.[N].className
    string    类名
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.date
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.day
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.hours
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.minutes
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.month
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.nanos
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.seconds
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.time
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].createTime.year
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].extAttrs.[N].id
    integer    ID
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.date
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.day
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.month
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.time
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].lastUpdateTime.year
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].extAttrs.[N].name
    string    名称
  unitType.measuringUnitList.[N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  unitType.measuringUnitList.[N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  unitType.measuringUnitList.[N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.className
    string    类名
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.code
    string    租户编码
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.date
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.day
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.hours
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.month
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.time
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.createTime.year
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.description
    string    描述
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.id
    integer    ID
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.name
    string    名称
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.measuringUnitList.[N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  unitType.measuringUnitList.[N].extAttrs.[N].type
    string    类型
  unitType.measuringUnitList.[N].extAttrs.[N].value
    object    值
  unitType.measuringUnitList.[N].id
    integer    ID
  unitType.measuringUnitList.[N].lastUpdateTime.date
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.day
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.hours
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.minutes
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.month
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.nanos
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.seconds
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.time
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].lastUpdateTime.year
    integer    -
  unitType.measuringUnitList.[N].measuringUnitCode
    string    计量单位编码
  unitType.measuringUnitList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].name
    string    名称
  unitType.measuringUnitList.[N].nameEn
    string    英文名称
  unitType.measuringUnitList.[N].rdmDeleteFlag
    integer    是否删除标识
  unitType.measuringUnitList.[N].rdmExtensionType
    string    扩展类型
  unitType.measuringUnitList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.measuringUnitList.[N].tenant.className
    string    类名
  unitType.measuringUnitList.[N].tenant.code
    string    租户编码
  unitType.measuringUnitList.[N].tenant.createTime.date
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.day
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.hours
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.minutes
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.month
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.nanos
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.seconds
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.time
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].tenant.createTime.year
    integer    -
  unitType.measuringUnitList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].tenant.dataSource
    string    租户使用的数据源名称
  unitType.measuringUnitList.[N].tenant.description
    string    描述
  unitType.measuringUnitList.[N].tenant.disableFlag
    boolean    失效标识
  unitType.measuringUnitList.[N].tenant.id
    integer    ID
  unitType.measuringUnitList.[N].tenant.kiaguid
    string    KIA密级
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.date
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.day
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.hours
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.minutes
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.month
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.nanos
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.seconds
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.time
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  unitType.measuringUnitList.[N].tenant.lastUpdateTime.year
    integer    -
  unitType.measuringUnitList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.measuringUnitList.[N].tenant.name
    string    名称
  unitType.measuringUnitList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  unitType.measuringUnitList.[N].tenant.rdmExtensionType
    string    扩展类型
  unitType.measuringUnitList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.measuringUnitList.[N].tenant.securityLevel
    string    安全密级
  unitType.measuringUnitList.[N].unitSymbol
    string    单位符号
  unitType.measuringUnitList.[N].unitType.clazz
    string    类名称
  unitType.measuringUnitList.[N].unitType.id
    integer    ID
  unitType.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.name
    string    名称
  unitType.nameEn
    string    英文名称
  unitType.rdmDeleteFlag
    integer    是否删除标识
  unitType.rdmExtensionType
    string    扩展类型
  unitType.rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.tenant.className
    string    类名
  unitType.tenant.code
    string    租户编码
  unitType.tenant.createTime.date
    integer    -
  unitType.tenant.createTime.day
    integer    -
  unitType.tenant.createTime.hours
    integer    -
  unitType.tenant.createTime.minutes
    integer    -
  unitType.tenant.createTime.month
    integer    -
  unitType.tenant.createTime.nanos
    integer    -
  unitType.tenant.createTime.seconds
    integer    -
  unitType.tenant.createTime.time
    integer    -
  unitType.tenant.createTime.timezoneOffset
    integer    -
  unitType.tenant.createTime.year
    integer    -
  unitType.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  unitType.tenant.dataSource
    string    租户使用的数据源名称
  unitType.tenant.description
    string    描述
  unitType.tenant.disableFlag
    boolean    失效标识
  unitType.tenant.id
    integer    ID
  unitType.tenant.kiaguid
    string    KIA密级
  unitType.tenant.lastUpdateTime.date
    integer    -
  unitType.tenant.lastUpdateTime.day
    integer    -
  unitType.tenant.lastUpdateTime.hours
    integer    -
  unitType.tenant.lastUpdateTime.minutes
    integer    -
  unitType.tenant.lastUpdateTime.month
    integer    -
  unitType.tenant.lastUpdateTime.nanos
    integer    -
  unitType.tenant.lastUpdateTime.seconds
    integer    -
  unitType.tenant.lastUpdateTime.time
    integer    -
  unitType.tenant.lastUpdateTime.timezoneOffset
    integer    -
  unitType.tenant.lastUpdateTime.year
    integer    -
  unitType.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  unitType.tenant.name
    string    名称
  unitType.tenant.rdmDeleteFlag
    integer    是否删除标识
  unitType.tenant.rdmExtensionType
    string    扩展类型
  unitType.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  unitType.tenant.securityLevel
    string    安全密级
  unitType.unitGbFlag
    boolean    是否国标单位
  unitType.unitTypeCode
    string    单位分类编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
