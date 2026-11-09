# UpdateByConditionTagLink

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/TagLink/updateByCondition`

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
  --params.condition.conditions.[N].conditionName
    optional    string    body    条件名-实体对象属性名
  --params.condition.conditions.[N].conditionValue
    optional    string    body    查询条件值(已过时)
  --params.condition.conditions.[N].conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --params.condition.conditions.[N].conditions.[N]
    optional    array<string>    body    查询条件列表。
  --params.condition.conditions.[N].ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --params.condition.conditions.[N].joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --params.condition.conditions.[N].joiner
    optional    string    body    是否忽略大小写，默认为否
  --params.condition.conditions.[N].operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --params.condition.conditions.[N].preCondition
    optional    string    body    当前condition对象的上一层级
  --params.condition.decrypt
    optional    boolean    body    是否加密
  --params.condition.entityType
    optional    string    body    实体类型
  --params.condition.filter.conditionName
    optional    string    body    条件名-实体对象属性名
  --params.condition.filter.conditionValue
    optional    string    body    查询条件值(已过时)
  --params.condition.filter.conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --params.condition.filter.conditions.[N]
    optional    array<string>    body    查询条件列表。
  --params.condition.filter.ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --params.condition.filter.joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --params.condition.filter.joiner
    optional    string    body    是否忽略大小写，默认为否
  --params.condition.filter.operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --params.condition.filter.preCondition
    optional    string    body    当前condition对象的上一层级
  --params.condition.isNeedTotal
    optional    boolean    body    是否需要查询总记录数
  --params.condition.isPresentAll
    optional    boolean    body    是否需要展示所有参考对象信息
  --params.condition.needPresentDetail.[N]
    optional    array<string>    body    需要展示详细信息的参考对象
  --params.condition.orderBy
    optional    string    body    排序字段
  --params.condition.orderByTableAlias
    optional    string    body    排序字段的表别名
  --params.condition.publicData
    optional    string    body    多租查询参数
  --params.condition.sort
    optional    string    body    排序方向
  --params.condition.sorts.[N].orderBy
    optional    string    body    排序字段
  --params.condition.sorts.[N].sort
    optional    string    body    排序方式（asc/desc）
  --params.condition.sorts.[N].sortInfo
    optional    string    body    排序信息。
  --params.condition.sorts.[N].sortInfoOrderBy
    optional    string    body    排序信息字段。
  --params.updateDTO.createTime.date
    optional    integer    body    -
  --params.updateDTO.createTime.hours
    optional    integer    body    -
  --params.updateDTO.createTime.minutes
    optional    integer    body    -
  --params.updateDTO.createTime.month
    optional    integer    body    -
  --params.updateDTO.createTime.nanos
    optional    integer    body    -
  --params.updateDTO.createTime.seconds
    optional    integer    body    -
  --params.updateDTO.createTime.time
    optional    integer    body    -
  --params.updateDTO.createTime.year
    optional    integer    body    -
  --params.updateDTO.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.id
    optional    integer    body    ID
  --params.updateDTO.lastUpdateTime.date
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.hours
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.minutes
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.month
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.nanos
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.seconds
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.time
    optional    integer    body    -
  --params.updateDTO.lastUpdateTime.year
    optional    integer    body    -
  --params.updateDTO.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.updateDTO.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionTagLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionTagLink --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "condition": {
        "conditions": [
          {
            "conditionName": "string",
            "conditionValue": "string",
            "conditionValues": [
              {}
            ],
            "conditions": [
              {}
            ],
            "ignoreStr": true,
            "joinTableAlias": "string",
            "joiner": "string",
            "operator": "string",
            "preCondition": "string"
          }
        ],
        "decrypt": true,
        "entityType": "string",
        "filter": {
          "conditionName": "string",
          "conditionValue": "string",
          "conditionValues": [
            {}
          ],
          "conditions": [
            {}
          ],
          "ignoreStr": true,
          "joinTableAlias": "string",
          "joiner": "string",
          "operator": "string",
          "preCondition": "string"
        },
        "isNeedTotal": true,
        "isPresentAll": true,
        "needPresentDetail": [
          {}
        ],
        "orderBy": "string",
        "orderByTableAlias": "string",
        "publicData": "EXCLUDE_PUBLIC_DATA",
        "sort": "string",
        "sorts": [
          {
            "orderBy": "string",
            "sort": "string",
            "sortInfo": "string",
            "sortInfoOrderBy": "string"
          }
        ]
      },
      "updateDTO": {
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
hcloud IDT UpdateByConditionTagLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
    string    实体描述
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
    string    实体姓名
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.className
    string    类名
  [N].source.createTime.date
    integer    -
  [N].source.createTime.day
    integer    -
  [N].source.createTime.hours
    integer    -
  [N].source.createTime.minutes
    integer    -
  [N].source.createTime.month
    integer    -
  [N].source.createTime.nanos
    integer    -
  [N].source.createTime.seconds
    integer    -
  [N].source.createTime.time
    integer    -
  [N].source.createTime.timezoneOffset
    integer    -
  [N].source.createTime.year
    integer    -
  [N].source.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.description
    string    描述
  [N].source.group.className
    string    类名
  [N].source.group.color.alias
    string    -
  [N].source.group.color.cnName
    string    -
  [N].source.group.color.code
    string    -
  [N].source.group.color.enName
    string    -
  [N].source.group.createTime.date
    integer    -
  [N].source.group.createTime.day
    integer    -
  [N].source.group.createTime.hours
    integer    -
  [N].source.group.createTime.minutes
    integer    -
  [N].source.group.createTime.month
    integer    -
  [N].source.group.createTime.nanos
    integer    -
  [N].source.group.createTime.seconds
    integer    -
  [N].source.group.createTime.time
    integer    -
  [N].source.group.createTime.timezoneOffset
    integer    -
  [N].source.group.createTime.year
    integer    -
  [N].source.group.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.group.description
    string    描述
  [N].source.group.fullPath
    string    用于存储当前节点全路径
  [N].source.group.id
    integer    ID
  [N].source.group.kiaguid
    string    KIA密级
  [N].source.group.lastUpdateTime.date
    integer    -
  [N].source.group.lastUpdateTime.day
    integer    -
  [N].source.group.lastUpdateTime.hours
    integer    -
  [N].source.group.lastUpdateTime.minutes
    integer    -
  [N].source.group.lastUpdateTime.month
    integer    -
  [N].source.group.lastUpdateTime.nanos
    integer    -
  [N].source.group.lastUpdateTime.seconds
    integer    -
  [N].source.group.lastUpdateTime.time
    integer    -
  [N].source.group.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.group.lastUpdateTime.year
    integer    -
  [N].source.group.leafFlag
    boolean    是否叶子节点
  [N].source.group.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.group.name
    string    名称
  [N].source.group.nameCn
    string    中文名称
  [N].source.group.nameEn
    string    英文名称
  [N].source.group.parentNode.clazz
    string    类名称
  [N].source.group.parentNode.id
    integer    ID
  [N].source.group.rawFullPath
    string    用于存储当前节点原始全路径
  [N].source.group.rdmDeleteFlag
    integer    是否删除标识
  [N].source.group.rdmExtensionType
    string    扩展类型
  [N].source.group.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.group.rootNode.clazz
    string    类名称
  [N].source.group.rootNode.id
    integer    ID
  [N].source.group.securityLevel
    string    安全密级
  [N].source.group.tenant.className
    string    类名
  [N].source.group.tenant.code
    string    租户编码
  [N].source.group.tenant.createTime.date
    integer    -
  [N].source.group.tenant.createTime.day
    integer    -
  [N].source.group.tenant.createTime.hours
    integer    -
  [N].source.group.tenant.createTime.minutes
    integer    -
  [N].source.group.tenant.createTime.month
    integer    -
  [N].source.group.tenant.createTime.nanos
    integer    -
  [N].source.group.tenant.createTime.seconds
    integer    -
  [N].source.group.tenant.createTime.time
    integer    -
  [N].source.group.tenant.createTime.timezoneOffset
    integer    -
  [N].source.group.tenant.createTime.year
    integer    -
  [N].source.group.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.group.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.group.tenant.description
    string    描述
  [N].source.group.tenant.disableFlag
    boolean    失效标识
  [N].source.group.tenant.id
    integer    ID
  [N].source.group.tenant.kiaguid
    string    KIA密级
  [N].source.group.tenant.lastUpdateTime.date
    integer    -
  [N].source.group.tenant.lastUpdateTime.day
    integer    -
  [N].source.group.tenant.lastUpdateTime.hours
    integer    -
  [N].source.group.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.group.tenant.lastUpdateTime.month
    integer    -
  [N].source.group.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.group.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.group.tenant.lastUpdateTime.time
    integer    -
  [N].source.group.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.group.tenant.lastUpdateTime.year
    integer    -
  [N].source.group.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.group.tenant.name
    string    名称
  [N].source.group.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.group.tenant.rdmExtensionType
    string    扩展类型
  [N].source.group.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.group.tenant.securityLevel
    string    安全密级
  [N].source.id
    integer    ID
  [N].source.kiaguid
    string    KIA密级
  [N].source.lastUpdateTime.date
    integer    -
  [N].source.lastUpdateTime.day
    integer    -
  [N].source.lastUpdateTime.hours
    integer    -
  [N].source.lastUpdateTime.minutes
    integer    -
  [N].source.lastUpdateTime.month
    integer    -
  [N].source.lastUpdateTime.nanos
    integer    -
  [N].source.lastUpdateTime.seconds
    integer    -
  [N].source.lastUpdateTime.time
    integer    -
  [N].source.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.lastUpdateTime.year
    integer    -
  [N].source.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.name
    string    名称
  [N].source.nameCn
    string    中文名称
  [N].source.nameEn
    string    英文名称
  [N].source.rdmDeleteFlag
    integer    是否删除标识
  [N].source.rdmExtensionType
    string    扩展类型
  [N].source.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.securityLevel
    string    安全密级
  [N].source.tenant.className
    string    类名
  [N].source.tenant.code
    string    租户编码
  [N].source.tenant.createTime.date
    integer    -
  [N].source.tenant.createTime.day
    integer    -
  [N].source.tenant.createTime.hours
    integer    -
  [N].source.tenant.createTime.minutes
    integer    -
  [N].source.tenant.createTime.month
    integer    -
  [N].source.tenant.createTime.nanos
    integer    -
  [N].source.tenant.createTime.seconds
    integer    -
  [N].source.tenant.createTime.time
    integer    -
  [N].source.tenant.createTime.timezoneOffset
    integer    -
  [N].source.tenant.createTime.year
    integer    -
  [N].source.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.tenant.dataSource
    string    租户使用的数据源名称
  [N].source.tenant.description
    string    描述
  [N].source.tenant.disableFlag
    boolean    失效标识
  [N].source.tenant.id
    integer    ID
  [N].source.tenant.kiaguid
    string    KIA密级
  [N].source.tenant.lastUpdateTime.date
    integer    -
  [N].source.tenant.lastUpdateTime.day
    integer    -
  [N].source.tenant.lastUpdateTime.hours
    integer    -
  [N].source.tenant.lastUpdateTime.minutes
    integer    -
  [N].source.tenant.lastUpdateTime.month
    integer    -
  [N].source.tenant.lastUpdateTime.nanos
    integer    -
  [N].source.tenant.lastUpdateTime.seconds
    integer    -
  [N].source.tenant.lastUpdateTime.time
    integer    -
  [N].source.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].source.tenant.lastUpdateTime.year
    integer    -
  [N].source.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].source.tenant.name
    string    名称
  [N].source.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].source.tenant.rdmExtensionType
    string    扩展类型
  [N].source.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].source.tenant.securityLevel
    string    安全密级
  [N].source.type.alias
    string    -
  [N].source.type.cnName
    string    -
  [N].source.type.code
    string    -
  [N].source.type.enName
    string    -
  [N].target.className
    string    类名
  [N].target.createTime.date
    integer    -
  [N].target.createTime.day
    integer    -
  [N].target.createTime.hours
    integer    -
  [N].target.createTime.minutes
    integer    -
  [N].target.createTime.month
    integer    -
  [N].target.createTime.nanos
    integer    -
  [N].target.createTime.seconds
    integer    -
  [N].target.createTime.time
    integer    -
  [N].target.createTime.timezoneOffset
    integer    -
  [N].target.createTime.year
    integer    -
  [N].target.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.id
    integer    ID
  [N].target.lastUpdateTime.date
    integer    -
  [N].target.lastUpdateTime.day
    integer    -
  [N].target.lastUpdateTime.hours
    integer    -
  [N].target.lastUpdateTime.minutes
    integer    -
  [N].target.lastUpdateTime.month
    integer    -
  [N].target.lastUpdateTime.nanos
    integer    -
  [N].target.lastUpdateTime.seconds
    integer    -
  [N].target.lastUpdateTime.time
    integer    -
  [N].target.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.lastUpdateTime.year
    integer    -
  [N].target.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.rdmDeleteFlag
    integer    是否删除标识
  [N].target.rdmExtensionType
    string    扩展类型
  [N].target.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.className
    string    类名
  [N].target.tenant.code
    string    租户编码
  [N].target.tenant.createTime.date
    integer    -
  [N].target.tenant.createTime.day
    integer    -
  [N].target.tenant.createTime.hours
    integer    -
  [N].target.tenant.createTime.minutes
    integer    -
  [N].target.tenant.createTime.month
    integer    -
  [N].target.tenant.createTime.nanos
    integer    -
  [N].target.tenant.createTime.seconds
    integer    -
  [N].target.tenant.createTime.time
    integer    -
  [N].target.tenant.createTime.timezoneOffset
    integer    -
  [N].target.tenant.createTime.year
    integer    -
  [N].target.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.tenant.dataSource
    string    租户使用的数据源名称
  [N].target.tenant.description
    string    描述
  [N].target.tenant.disableFlag
    boolean    失效标识
  [N].target.tenant.id
    integer    ID
  [N].target.tenant.kiaguid
    string    KIA密级
  [N].target.tenant.lastUpdateTime.date
    integer    -
  [N].target.tenant.lastUpdateTime.day
    integer    -
  [N].target.tenant.lastUpdateTime.hours
    integer    -
  [N].target.tenant.lastUpdateTime.minutes
    integer    -
  [N].target.tenant.lastUpdateTime.month
    integer    -
  [N].target.tenant.lastUpdateTime.nanos
    integer    -
  [N].target.tenant.lastUpdateTime.seconds
    integer    -
  [N].target.tenant.lastUpdateTime.time
    integer    -
  [N].target.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].target.tenant.lastUpdateTime.year
    integer    -
  [N].target.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].target.tenant.name
    string    名称
  [N].target.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].target.tenant.rdmExtensionType
    string    扩展类型
  [N].target.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].target.tenant.securityLevel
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
    "source": {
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
    },
    "target": {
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
