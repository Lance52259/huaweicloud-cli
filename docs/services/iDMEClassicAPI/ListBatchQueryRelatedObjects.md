# ListBatchQueryRelatedObjects

本接口用于批量查询指定关系实体所关联的源模型或目标模型的所有实例信息，返回结果包含实例的具体属性。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/batchQueryRelatedObjects/{{pageSizePath}}/{{curPagePath}}`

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
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
  --params.isNeedTotal
    optional    boolean    body    **参数解释：**
    
    是否需要查询总记录数。开启后响应中的pageInfo将包含准确的totalRows和totalPages，但可能影响查询性能。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - true：需要。
    - false：不需要。
    
    **默认取值：**
    
    false。
  --params.latestOnly
    optional    boolean    body    **参数解释：**
    
    是否仅返回关联的最新版本目标模型数据实例。此参数仅当源模型或目标模型为M-V模型实体时生效。
    
    **约束限制：**
    
    仅对M-V模型实体有效。
    
    **取值范围：**
    
    - true：仅返回关联的最新版本目标模型数据实例。
    - false：返回关联的所有版本目标模型数据实例。
    
    **默认取值：**
    
    false。
  --params.objectIds.[N]
    optional    array<string>    body    **参数解释：**
    批量查询对象标识列表，与role参数配合使用。
    
    **约束限制：**
    
    - 当role为SOURCE或TARGET时，值为角色对应数据实例ID列表。
    - 当role为SOURCE_TYPE或TARGET_TYPE时，值为角色对应的数据模型的英文名称列表。
    
    **取值范围：**
    
    - role为SOURCE或TARGET时：-9223372036854775808~9223372036854775807的整数。
    - role为SOURCE_TYPE或TARGET_TYPE时：以大写字母开头，只能包含字母、数字、“_”，且长度为1-60个字符。
    
    **默认取值：**
    
    不涉及。
  --params.role
    optional    string    body    **参数解释：**
    
    查询角色，用于指定按哪种角色维度批量查询关联模型实例。
    
    **约束限制：**
    
    必须与objectIds配合使用。
    
    **取值范围：**
    
    - TARGET：目标模型。
    - SOURCE：源模型。
    - TARGET_TYPE：目标模型对应的英文名称。
    - SOURCE_TYPE：源模型对应的英文名称。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI ListBatchQueryRelatedObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI ListBatchQueryRelatedObjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "isNeedTotal": true,
      "latestOnly": true,
      "objectIds": [
        {}
      ],
      "role": "SOURCE"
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
hcloud iDMEClassicAPI ListBatchQueryRelatedObjects --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].objectId
    string    **参数解释：**
    
    数据实例ID。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].relatedList.[N].id
    string    **参数解释：**
    
    唯一标识，系统生成的根节点主键ID。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].relatedList.[N].creator
    string    **参数解释：**
    
    创建者账号，标识创建该根节点的用户。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].modifier
    string    **参数解释：**
    
    更新者账号，标识最后更新该根节点的用户。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].lastUpdateTime
    string    **参数解释：**
    
    最后的修改时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].rdmExtensionType
    string    **参数解释：**
    
    扩展类型，标识对象的扩展类别。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].relatedList.[N].tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].relatedList.[N].tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].relatedList.[N].tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedList.[N].tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].relatedList.[N].className
    string    **参数解释：**
    
    类名，标识对象的Java类名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].id
    string    **参数解释：**
    
    唯一标识，系统生成的根节点主键ID。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].relatedEntityList.[N].creator
    string    **参数解释：**
    
    创建者账号，标识创建该根节点的用户。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].modifier
    string    **参数解释：**
    
    更新者账号，标识最后更新该根节点的用户。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].lastUpdateTime
    string    **参数解释：**
    
    最后的修改时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].rdmExtensionType
    string    **参数解释：**
    
    扩展类型，标识对象的扩展类别。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].relatedEntityList.[N].tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].relatedEntityList.[N].tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].relatedEntityList.[N].tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].relatedEntityList.[N].tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].relatedEntityList.[N].className
    string    **参数解释：**
    
    类名，标识对象的Java类名称。
    
    **取值范围：**
    
    不涉及。
  errors.[N]
    array<string>    **参数解释：**
    
    异常信息，当请求失败时返回具体的错误描述。
    
    **取值范围：**
    
    不涉及。
  pageInfo.curPage
    integer    **参数解释：**
    
    当前页码，标识当前返回结果所在的页数。
    
    **取值范围：**
    
    不涉及。
  pageInfo.pageSize
    integer    **参数解释：**
    
    每页大小，标识每页返回的记录数量。
    
    **取值范围：**
    
    不涉及。
  pageInfo.totalRows
    integer    **参数解释：**
    
    总行数，标识符合查询条件的总记录数。
    
    **取值范围：**
    
    不涉及。
  pageInfo.totalPages
    integer    **参数解释：**
    
    总页数，标识符合查询条件的总页数。
    
    **取值范围：**
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"objectId\": \"614786412419489792\",\n      \"relatedList\": [\n        {\n          \"id\": \"614786496192323584\",\n          \"creator\": \"xdmAdmin\",\n          \"createTime\": 2024-03-28T03:42:02.873+0000,\n          \"modifier\": \"xdmAdmin\",\n          \"lastUpdateTime\": 2024-03-28T03:42:02.873+0000,\n          \"rdmExtensionType\": \"Student\",\n          \"tenant\": {\n            \"id\": \"-1\",\n            \"creator\": \"xdmAdmin\",\n            \"createTime\": 2024-03-28T03:28:34.795+0000,\n            \"modifier\": \"xdmAdmin\",\n            \"lastUpdateTime\": 2024-03-28T03:28:34.795+0000,\n            \"rdmExtensionType\": \"Tenant\",\n            \"tenant\": null,\n            \"className\": \"Tenant\",\n            \"name\": \"basicTenant\",\n            \"description\": \"默认租户\",\n            \"code\": \"basicTenant\",\n            \"disableFlag\": false,\n            \"dataSource\": \"DefaultDataSource\"\n          },\n          \"className\": \"Student\"\n        }\n      ],\n      \"relatedEntityList\": null\n    }\n  ],\n  \"errors\": [],\n  \"pageInfo\": {\n    \"curPage\": 1,\n    \"pageSize\": 1000,\n    \"totalRows\": 1,\n    \"totalPages\": 1\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
