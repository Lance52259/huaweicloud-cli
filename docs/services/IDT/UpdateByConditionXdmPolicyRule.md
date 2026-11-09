# UpdateByConditionXdmPolicyRule

updateByCondition

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMPolicyRule/updateByCondition`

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
  --params.updateDTO.conditionJson.[N]
    optional    array<object>    body    规则条件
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
  --params.updateDTO.expression
    optional    string    body    表达式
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
  --params.updateDTO.policy.clazz
    optional    string    body    类名称
  --params.updateDTO.policy.id
    optional    integer    body    ID
  --params.updateDTO.rdmExtensionType
    optional    string    body    扩展类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT UpdateByConditionXdmPolicyRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UpdateByConditionXdmPolicyRule --skeleton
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
        "conditionJson": [
          {}
        ],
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
        "expression": "string",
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
        "policy": {
          "clazz": "string",
          "id": 0
        },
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
hcloud IDT UpdateByConditionXdmPolicyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].className
    string    类名
  [N].conditionJson.[N]
    array<object>    规则条件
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
  [N].expression
    string    表达式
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
  [N].policy.className
    string    类名
  [N].policy.controlledObjectId
    integer    受控对象id
  [N].policy.controlledObjectName
    string    中文描述
    控制对象名称， 当控制对象为数据实体时，就是数据实体名称，属性时，就是属性名称
  [N].policy.controlledObjectType
    string    受控对象类型
  [N].policy.createTime.date
    integer    -
  [N].policy.createTime.day
    integer    -
  [N].policy.createTime.hours
    integer    -
  [N].policy.createTime.minutes
    integer    -
  [N].policy.createTime.month
    integer    -
  [N].policy.createTime.nanos
    integer    -
  [N].policy.createTime.seconds
    integer    -
  [N].policy.createTime.time
    integer    -
  [N].policy.createTime.timezoneOffset
    integer    -
  [N].policy.createTime.year
    integer    -
  [N].policy.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.dataEntityId
    integer    数据实体id
  [N].policy.id
    integer    ID
  [N].policy.lastUpdateTime.date
    integer    -
  [N].policy.lastUpdateTime.day
    integer    -
  [N].policy.lastUpdateTime.hours
    integer    -
  [N].policy.lastUpdateTime.minutes
    integer    -
  [N].policy.lastUpdateTime.month
    integer    -
  [N].policy.lastUpdateTime.nanos
    integer    -
  [N].policy.lastUpdateTime.seconds
    integer    -
  [N].policy.lastUpdateTime.time
    integer    -
  [N].policy.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.lastUpdateTime.year
    integer    -
  [N].policy.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.negtive
    boolean    是否黑名单
  [N].policy.policySet.className
    string    类名
  [N].policy.policySet.code
    string    编码
  [N].policy.policySet.createTime.date
    integer    -
  [N].policy.policySet.createTime.day
    integer    -
  [N].policy.policySet.createTime.hours
    integer    -
  [N].policy.policySet.createTime.minutes
    integer    -
  [N].policy.policySet.createTime.month
    integer    -
  [N].policy.policySet.createTime.nanos
    integer    -
  [N].policy.policySet.createTime.seconds
    integer    -
  [N].policy.policySet.createTime.time
    integer    -
  [N].policy.policySet.createTime.timezoneOffset
    integer    -
  [N].policy.policySet.createTime.year
    integer    -
  [N].policy.policySet.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.description
    string    中文描述
  [N].policy.policySet.descriptionEn
    string    英文描述
  [N].policy.policySet.fullPath
    string    用于存储当前节点全路径
  [N].policy.policySet.id
    integer    ID
  [N].policy.policySet.lastUpdateTime.date
    integer    -
  [N].policy.policySet.lastUpdateTime.day
    integer    -
  [N].policy.policySet.lastUpdateTime.hours
    integer    -
  [N].policy.policySet.lastUpdateTime.minutes
    integer    -
  [N].policy.policySet.lastUpdateTime.month
    integer    -
  [N].policy.policySet.lastUpdateTime.nanos
    integer    -
  [N].policy.policySet.lastUpdateTime.seconds
    integer    -
  [N].policy.policySet.lastUpdateTime.time
    integer    -
  [N].policy.policySet.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.policySet.lastUpdateTime.year
    integer    -
  [N].policy.policySet.leafFlag
    boolean    是否叶子节点
  [N].policy.policySet.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.name
    string    中文名称
  [N].policy.policySet.nameEn
    string    英文名称
  [N].policy.policySet.parentNode.clazz
    string    类名称
  [N].policy.policySet.parentNode.id
    integer    ID
  [N].policy.policySet.rawFullPath
    string    用于存储当前节点原始全路径
  [N].policy.policySet.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.policySet.rdmExtensionType
    string    扩展类型
  [N].policy.policySet.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.policySet.rootNode.clazz
    string    类名称
  [N].policy.policySet.rootNode.id
    integer    ID
  [N].policy.policySet.tenant.className
    string    类名
  [N].policy.policySet.tenant.code
    string    租户编码
  [N].policy.policySet.tenant.createTime.date
    integer    -
  [N].policy.policySet.tenant.createTime.day
    integer    -
  [N].policy.policySet.tenant.createTime.hours
    integer    -
  [N].policy.policySet.tenant.createTime.minutes
    integer    -
  [N].policy.policySet.tenant.createTime.month
    integer    -
  [N].policy.policySet.tenant.createTime.nanos
    integer    -
  [N].policy.policySet.tenant.createTime.seconds
    integer    -
  [N].policy.policySet.tenant.createTime.time
    integer    -
  [N].policy.policySet.tenant.createTime.timezoneOffset
    integer    -
  [N].policy.policySet.tenant.createTime.year
    integer    -
  [N].policy.policySet.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.tenant.dataSource
    string    租户使用的数据源名称
  [N].policy.policySet.tenant.description
    string    描述
  [N].policy.policySet.tenant.disableFlag
    boolean    失效标识
  [N].policy.policySet.tenant.id
    integer    ID
  [N].policy.policySet.tenant.kiaguid
    string    KIA密级
  [N].policy.policySet.tenant.lastUpdateTime.date
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.day
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.hours
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.minutes
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.month
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.nanos
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.seconds
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.time
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.policySet.tenant.lastUpdateTime.year
    integer    -
  [N].policy.policySet.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.policySet.tenant.name
    string    名称
  [N].policy.policySet.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.policySet.tenant.rdmExtensionType
    string    扩展类型
  [N].policy.policySet.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.policySet.tenant.securityLevel
    string    安全密级
  [N].policy.principal.clazz
    string    类名称
  [N].policy.principal.id
    integer    ID
  [N].policy.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.rdmExtensionType
    string    扩展类型
  [N].policy.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.tenant.className
    string    类名
  [N].policy.tenant.code
    string    租户编码
  [N].policy.tenant.createTime.date
    integer    -
  [N].policy.tenant.createTime.day
    integer    -
  [N].policy.tenant.createTime.hours
    integer    -
  [N].policy.tenant.createTime.minutes
    integer    -
  [N].policy.tenant.createTime.month
    integer    -
  [N].policy.tenant.createTime.nanos
    integer    -
  [N].policy.tenant.createTime.seconds
    integer    -
  [N].policy.tenant.createTime.time
    integer    -
  [N].policy.tenant.createTime.timezoneOffset
    integer    -
  [N].policy.tenant.createTime.year
    integer    -
  [N].policy.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.tenant.dataSource
    string    租户使用的数据源名称
  [N].policy.tenant.description
    string    描述
  [N].policy.tenant.disableFlag
    boolean    失效标识
  [N].policy.tenant.id
    integer    ID
  [N].policy.tenant.kiaguid
    string    KIA密级
  [N].policy.tenant.lastUpdateTime.date
    integer    -
  [N].policy.tenant.lastUpdateTime.day
    integer    -
  [N].policy.tenant.lastUpdateTime.hours
    integer    -
  [N].policy.tenant.lastUpdateTime.minutes
    integer    -
  [N].policy.tenant.lastUpdateTime.month
    integer    -
  [N].policy.tenant.lastUpdateTime.nanos
    integer    -
  [N].policy.tenant.lastUpdateTime.seconds
    integer    -
  [N].policy.tenant.lastUpdateTime.time
    integer    -
  [N].policy.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].policy.tenant.lastUpdateTime.year
    integer    -
  [N].policy.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].policy.tenant.name
    string    名称
  [N].policy.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].policy.tenant.rdmExtensionType
    string    扩展类型
  [N].policy.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].policy.tenant.securityLevel
    string    安全密级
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
    "className": "string",
    "conditionJson": [
      {}
    ],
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
    "expression": "string",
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
    "policy": {
      "className": "string",
      "controlledObjectId": 0,
      "controlledObjectName": "string",
      "controlledObjectType": "string",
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
      "dataEntityId": 0,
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
      "negtive": true,
      "policySet": {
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
        "description": "string",
        "descriptionEn": "string",
        "fullPath": "string",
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
      "principal": {
        "clazz": "string",
        "id": 0
      },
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
