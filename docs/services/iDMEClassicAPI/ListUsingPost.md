# ListUsingPost

本接口用于根据查询条件，分页检索数据模型实例的基础属性与系统级元数据信息。
在调用本接口前，请确保目标数据模型已满足实例化条件：
1. 已在应用设计态完成数据模型（数据实体或关系实体）的创建与发布。具体操作请参见[创建数据实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0007.html)、[创建关系实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0022.html)和[应用发布](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0085.html)。
2. 已将对应应用成功部署至运行态。具体操作请参见[部署应用](https://support.huaweicloud.com/consog-idme/idme_consog_0022.html)。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/list/{{pageSizePath}}/{{curPagePath}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --curPagePath
    required    integer    path    **参数解释：**
    
    当前页数，从1开始计数。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    1。
  --identifier
    required    string    path    **参数解释：**
    
    应用的唯一标识。
    
    - 于2023年06月01日之前创建的应用，其唯一标识为该应用的名称。
    - 于2023年06月01日之后创建的应用，其唯一标识为该应用的ID。
    获取方法请参见[获取运行服务清单 - ListEnvs](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
  --modelName
    required    string    path    **参数解释：**
    
    数据模型的英文名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    以大写字母开头，只能包含字母、数字、“_”，且长度为1-60个字符。
    
    **默认取值：**
    
    不涉及。
  --pageSizePath
    required    integer    path    **参数解释：**
    
    分页大小，即每页返回的实例数量。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    1-1000。
    
    **默认取值：**
    
    不涉及。
  --curPage
    optional    integer    query    **参数解释：**
    
    当前页码，从1开始计数。当路径参数curPagePath未指定时生效。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    1。
  --endIndex
    optional    integer    query    **参数解释：**
    
    结束索引，用于指定查询结果的结束位置。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    0。
  --maxPageSize
    optional    integer    query    **参数解释：**
    
    最大分页数，用于限制返回的最大页数。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    1000。
  --pageSize
    optional    integer    query    **参数解释：**
    
    分页大小，即每页返回的实例数量。当路径参数pageSizePath未指定时生效。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    1000。
  --startIndex
    optional    integer    query    **参数解释：**
    
    起始索引，用于指定查询结果的起始位置。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    0。
  --totalPages
    optional    integer    query    **参数解释：**
    
    总页数，用于指定查询的总页数。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    0。
  --totalRows
    optional    integer    query    **参数解释：**
    
    总行数，用于指定查询的总行数。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    0。
  --applicationId
    optional    string    body    **参数解释：**
    
    应用ID，用于指定实例所属的应用。
    当URL路径中已能明确应用上下文时，此参数可不传。
    获取方法请参见[获取租户下的应用清单 - ListApps](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    由英文字母和数字组成，且长度固定为32个字符。
    
    **默认取值：**
    
    不涉及。
  --params.characterSet
    optional    string    body    **参数解释：**
    
    编码类型，用于指定查询的字符编码。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - ASCII：ASCII
    - BINARY：BINARY
    - GB2312：GB2312
    - GBK：GBK
    - UTF8：UTF8
    - UTF16：UTF16
    - UTF32：UTF32
    - UTF8MB4：UTF8MB4
    
    **默认取值：**
    
    UTF8。
  --params.conditions.[N].conditionName
    optional    string    body    **参数解释：**
    
    查询条件的名称（对应数据模型中属性的英文名称）。
    
    **约束限制：**
    
    该参数仅在conditions数组中生效。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.conditions.[N].conditionValue
    optional    string    body    **参数解释：**
    
    查询条件值（已过时）。
    此参数已废弃，不建议继续使用，建议使用替代参数conditionValues。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.conditions.[N].conditionValues.[N]
    optional    array<string>    body    **参数解释：**
    
    查询条件的值列表。
    
    **约束限制：**
    
    仅在conditions数组中生效。
    
    **取值范围：**
    
    - 非多值约束属性：operator为in时有多个值，operator为其他操作符时均为单个值。
    - 多值约束属性：operator为contains或=时，取值为多个值。operator为其他操作符时均为单个值。
    
    **默认取值：**
    
    不涉及。
  --params.conditions.[N].ignoreStr
    optional    boolean    body    **参数解释：**
    
    是否忽略大小写。
    
    **约束限制：**
    
    仅在conditions数组中生效。
    
    **取值范围：**
    
    - true：表示忽略。
    - false：表示不忽略。
    
    **默认取值：**
    
    false。
  --params.conditions.[N].joinTableAlias
    optional    string    body    **参数解释：**
    
    关联查询时被关联表的别名。
    
    **约束限制：**
    
    仅在conditions数组中生效。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.conditions.[N].joiner
    optional    string    body    **参数解释：**
    
    连接符，用于连接conditions中的条件对象，定义条件间的逻辑关系。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - and：与连接。
    - or：或连接。
    
    **默认取值：**
    
    不涉及。
  --params.conditions.[N].operator
    optional    string    body    **参数解释：**
    
    操作符，用于定义查询条件的匹配规则。
    
    **约束限制：**
    
    - 仅在conditions数组中生效。
    - “多值”为“是”的属性支持使用contains、=、like、customLike、startWith、endWith、ISNULL。
    - “多值”为“否”的属性不支持使用contains。
    
    
    **取值范围：**
    
    - =：等于查询。
    - <：小于查询。
    - \>：大于查询。
    - \>=：大于等于查询。
    - <=：小于等于查询。
    - <>：不等于查询。
    - startWith：头匹配查询。
    - endWith：尾匹配查询。
    - like：模糊查询。
    - customLike：支持输入*或%的模糊查询。
    - in：包含查询。
    - not in：排除查询。
    - ISNULL：值为空查询。
    - NOTNULL：值不为空查询。
    - contains：包含查询。
    
    **默认取值：**
    
    不涉及。
  --params.decrypt
    optional    boolean    body    **参数解释：**
    
    是否对查询结果进行加密。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - true：加密。
    - false：不加密。
    
    **默认取值：**
    
    不涉及。
  --params.entityType
    optional    string    body    **参数解释：**
    
    实体类型，用于指定查询的目标实体类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - ENTITY：数据实体。
    - RRELATION：关系实体。
    
    **默认取值：**
    
    不涉及。
  --params.filter.conditionName
    optional    string    body    **参数解释：**
    
    查询条件的名称（对应数据模型中属性的英文名称）。
    
    **约束限制：**
    
    该参数仅在conditions数组中生效。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.filter.conditionValue
    optional    string    body    **参数解释：**
    
    查询条件值（已过时）。
    此参数已废弃，不建议继续使用，建议使用替代参数conditionValues。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.filter.conditionValues.[N]
    optional    array<string>    body    **参数解释：**
    
    查询条件的值列表。
    
    **约束限制：**
    
    仅在conditions数组中生效。
    
    **取值范围：**
    
    - 非多值约束属性：operator为in时有多个值，operator为其他操作符时均为单个值。
    - 多值约束属性：operator为contains或=时，取值为多个值。operator为其他操作符时均为单个值。
    
    **默认取值：**
    
    不涉及。
  --params.filter.ignoreStr
    optional    boolean    body    **参数解释：**
    
    是否忽略大小写。
    
    **约束限制：**
    
    仅在conditions数组中生效。
    
    **取值范围：**
    
    - true：表示忽略。
    - false：表示不忽略。
    
    **默认取值：**
    
    false。
  --params.filter.joinTableAlias
    optional    string    body    **参数解释：**
    
    关联查询时被关联表的别名。
    
    **约束限制：**
    
    仅在conditions数组中生效。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.filter.joiner
    optional    string    body    **参数解释：**
    
    连接符，用于连接conditions中的条件对象，定义条件间的逻辑关系。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - and：与连接。
    - or：或连接。
    
    **默认取值：**
    
    不涉及。
  --params.filter.operator
    optional    string    body    **参数解释：**
    
    操作符，用于定义查询条件的匹配规则。
    
    **约束限制：**
    
    - 仅在conditions数组中生效。
    - “多值”为“是”的属性支持使用contains、=、like、customLike、startWith、endWith、ISNULL。
    - “多值”为“否”的属性不支持使用contains。
    
    
    **取值范围：**
    
    - =：等于查询。
    - <：小于查询。
    - \>：大于查询。
    - \>=：大于等于查询。
    - <=：小于等于查询。
    - <>：不等于查询。
    - startWith：头匹配查询。
    - endWith：尾匹配查询。
    - like：模糊查询。
    - customLike：支持输入*或%的模糊查询。
    - in：包含查询。
    - not in：排除查询。
    - ISNULL：值为空查询。
    - NOTNULL：值不为空查询。
    - contains：包含查询。
    
    **默认取值：**
    
    不涉及。
  --params.isNeedTotal
    optional    boolean    body    **参数解释：**
    
    是否需要查询总记录数。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - true：需要。
    - false：不需要。
    
    **默认取值：**
    
    false。
  --params.isPresentAll
    optional    boolean    body    **参数解释：**
    
    是否需要展示所有参考对象信息。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - true：需要。
    - false：不需要。
    
    **默认取值：**
    
    false。
  --params.needPresentDetail.[N]
    optional    array<string>    body    **参数解释：**
    
    需要展示详细信息的参考对象。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.orderBy
    optional    string    body    **参数解释：**
    
    排序字段，按某个指定字段对查询结果进行排序。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.orderByTableAlias
    optional    string    body    **参数解释：**
    
    排序字段的表别名。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.publicData
    optional    string    body    **参数解释：**
    
    多租查询参数，用于控制是否包含公共租户数据。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - EXCLUDE_PUBLIC_DATA：不包括公共数据。
    - INCLUDE_PUBLIC_DATA：包括公共数据。
    - ONLY_NEED_PUBLIC_DATA：只有公共数据。
    
    **默认取值：**
    
    不涉及。
  --params.sort
    optional    string    body    **参数解释：**
    
    排序方向。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - ASC：表示升序。
    - DESC：表示降序。
    
    **默认取值：**
    
    ASC。
  --params.sorts.[N].characterSet.cnName
    optional    string    body    **参数解释：**
    
    中文名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.sorts.[N].characterSet.code
    optional    string    body    **参数解释：**
    
    编码值。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.sorts.[N].characterSet.enName
    optional    string    body    **参数解释：**
    
    英文名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.sorts.[N].orderBy
    optional    string    body    **参数解释：**
    
    排序字段，按指定字段对查询结果进行排序。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.sorts.[N].sort
    optional    string    body    **参数解释：**
    
    排序方向。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - ASC：表示升序。
    - DESC：表示降序。
    
    **默认取值：**
    
    ASC。
  --params.sorts.[N].sortInfo
    optional    string    body    **参数解释：**
    
    排序信息。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.sorts.[N].sortInfoOrderBy
    optional    string    body    **参数解释：**
    
    排序信息字段。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI ListUsingPost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI ListUsingPost --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "characterSet": "string",
      "conditions": [
        {
          "conditionName": "attrName",
          "conditionValue": "value",
          "conditionValues": [
            {}
          ],
          "ignoreStr": false,
          "joinTableAlias": "aliasName",
          "joiner": "and",
          "operator": "="
        }
      ],
      "decrypt": false,
      "entityType": "ENTITY",
      "filter": {
        "conditionName": "attrName",
        "conditionValue": "value",
        "conditionValues": [
          {}
        ],
        "ignoreStr": false,
        "joinTableAlias": "aliasName",
        "joiner": "and",
        "operator": "="
      },
      "isNeedTotal": true,
      "isPresentAll": true,
      "needPresentDetail": [
        {}
      ],
      "orderBy": "attrName",
      "orderByTableAlias": "attrAliasName",
      "publicData": "INCLUDE_PUBLIC_DATA",
      "sort": "ASC",
      "sorts": [
        {
          "characterSet": {
            "cnName": "GBK",
            "code": "GBK",
            "enName": "GBK"
          },
          "orderBy": "attrName",
          "sort": "ASC",
          "sortInfo": "attrName",
          "sortInfoOrderBy": "attrName"
        }
      ]
    }
  },
  "path": {
    "curPagePath": 1,
    "identifier": "value",
    "modelName": "value",
    "pageSizePath": 1
  },
  "query": {
    "curPage": 1,
    "endIndex": 1,
    "maxPageSize": 1,
    "pageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud iDMEClassicAPI ListUsingPost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释：**
    
    请求结果。
    
    **取值范围：**
    
    - SUCCESS：请求成功。
    - FAIL：请求失败。
  data.[N].aclEntry
    string    **参数解释：**
    
    访问控制列表。
    
    **取值范围：**
    
    不涉及。
  data.[N].className
    string    **参数解释：**
    
    类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].clsAttrs.[N]
    array<object>    **参数解释：**
    
    分类属性。
    
    **取值范围：**
    
    不涉及。
  data.[N].createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].creator
    string    **参数解释：**
    
    创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].disableFlag
    boolean    **参数解释：**
    
    失效标识。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效。
  data.[N].folder.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].folder.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].fullPath
    string    **参数解释：**
    
    用于存储当前节点全路径。
    
    **取值范围：**
    
    不涉及。
  data.[N].id
    string    **参数解释：**
    
    唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].leafFlag
    boolean    **参数解释：**
    
    是否为叶子节点。
    
    **取值范围：**
    
    - true：是叶子节点。
    - false：不是叶子节点。
  data.[N].lifecycleState.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].lifecycleState.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].lifecycleTemplate.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].lifecycleTemplate.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].modifier
    string    **参数解释：**
    
    更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].owner
    string    **参数解释：**
    
    拥有者。
    
    **取值范围：**
    
    不涉及。
  data.[N].parentNode.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].parentNode.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].rawFullPath
    string    **参数解释：**
    
    用于存储当前节点原始全路径。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].rdmExtensionType
    string    **参数解释：**
    
    扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmVersion
    integer    **参数解释：**
    
    系统版本。
    
    **取值范围：**
    
    不涉及。
  data.[N].rootNode.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].rootNode.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].tenant.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].tenant.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].uniqueKey
    string    **参数解释：**
    
    数据模型的唯一键约束属性。
    
    **取值范围：**
    
    不涉及。
  errors.[N]
    array<string>    **参数解释：**
    
    异常信息，当请求失败时返回具体的错误描述。
    
    **取值范围：**
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"aclEntry\": \"AclEntry\",\n      \"className\": \"PersistableModel\",\n      \"clsAttrs\": [],\n      \"createTime\": 2023-09-27T06:18:03.000+0000,\n      \"creator\": \"test1\",\n      \"disableFlag\": false,\n      \"folder\": {\n        \"clazz\": \"PersistableModel\",\n        \"id\": \"548451844855177200\"\n      },\n      \"fullPath\": \"/*/*/**\",\n      \"id\": \"548451844855177200\",\n      \"lastUpdateTime\": 2023-09-27T06:18:03.000+0000,\n      \"leafFlag\": false,\n      \"lifecycleState\": {\n        \"clazz\": \"PersistableModel\",\n        \"id\": \"548451844855177200\"\n      },\n      \"lifecycleTemplate\": {\n        \"clazz\": \"PersistableModel\",\n        \"id\": \"548451844855177200\"\n      },\n      \"modifier\": \"test1\",\n      \"owner\": \"test1\",\n      \"parentNode\": {\n        \"clazz\": \"PersistableModel\",\n        \"id\": \"548451844855177200\"\n      },\n      \"rawFullPath\": \"/**/**\",\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"PersistableModel\",\n      \"rdmVersion\": 1,\n      \"rootNode\": {\n        \"clazz\": \"PersistableModel\",\n        \"id\": \"548451844855177200\"\n      },\n      \"tenant\": {\n        \"clazz\": \"PersistableModel\",\n        \"id\": \"548451844855177200\"\n      },\n      \"uniqueKey\": \"id\"\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
