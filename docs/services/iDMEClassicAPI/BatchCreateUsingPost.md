# BatchCreateUsingPost

本接口用于在指定的数据模型（数据实体或关系实体）下，批量创建多个数据实例。调用成功后，将返回所有成功创建的实例信息列表。
在调用本接口前，请确保目标数据模型已满足实例化条件：
1. 已在应用设计态完成数据模型（数据实体或关系实体）的创建与发布。具体操作请参见[创建数据实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0007.html)、[创建关系实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0022.html)和[应用发布](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0085.html)。
2. 已将对应应用成功部署至运行态。具体操作请参见[部署应用](https://support.huaweicloud.com/consog-idme/idme_consog_0022.html)。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/batchCreate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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
  --params.[N].createTime
    optional    string    body    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    例如：2025-12-04T03:50:40.599+0000。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].creator
    optional    string    body    **参数解释：**
    
    创建者账号。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].id
    optional    string    body    **参数解释：**
    
    数据实例的唯一标识。
    如不填写，系统将自动生成。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --params.[N].lastUpdateTime
    optional    string    body    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    例如：2025-12-04T03:50:40.599+0000。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].modifier
    optional    string    body    **参数解释：**
    
    更新者账号。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].rdmExtensionType
    optional    string    body    **参数解释：**
    
    扩展类型，用于指定数据模型的具体扩展类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].tenant.clazz
    optional    string    body    **参数解释：**
    
    类名，用于指定引用对象的类类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].tenant.id
    optional    string    body    **参数解释：**
    
    数据实例ID，用于唯一标识引用的数据实例。
    获取方法请参见[分页查询实例 - ShowFindUsingPost](https://support.huaweicloud.com/api-idme/ShowFindUsingPost.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --params.[N].uniqueKey
    optional    string    body    **参数解释：**
    
    数据模型的唯一键属性，用于业务层面的唯一标识。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI BatchCreateUsingPost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI BatchCreateUsingPost --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": [
      {
        "createTime": "2023-12-02T03:03:07.695+0000",
        "creator": "test1",
        "id": 666,
        "lastUpdateTime": "2023-12-02T03:03:07.695+0000",
        "modifier": "test1",
        "rdmExtensionType": "PersistableModel",
        "tenant": {
          "clazz": "tenant",
          "id": -1
        },
        "uniqueKey": "union key new create"
      }
    ]
  },
  "path": {
    "identifier": "value",
    "modelName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud iDMEClassicAPI BatchCreateUsingPost --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].className
    string    **参数解释：**
    
    类名，表示数据实例的具体类类型。
    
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
  data.[N].id
    string    **参数解释：**
    
    数据实例的唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识，用于标识实例是否已被逻辑删除。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].rdmExtensionType
    string    **参数解释：**
    
    扩展类型，表示数据模型的具体扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmVersion
    integer    **参数解释：**
    
    系统版本号，用于标识实例的版本信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].modifier
    string    **参数解释：**
    
    更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].uniqueKey
    string    **参数解释：**
    
    数据模型的唯一键属性。
    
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
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"id\": \"65465412\",\n      \"creator\": \"test1\",\n      \"modifier\": \"XDM_Developer xxx\",\n      \"createTime\": 2023-12-06T09:15:29.556+0000,\n      \"lastUpdateTime\": 2023-12-06T09:15:29.556+0000,\n      \"rdmVersion\": 1,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"PersistableModel\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"modifier\": \"xdmAdmin\",\n        \"createTime\": 2023-12-01T01:25:21.000+0000,\n        \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"nameEn\": null,\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"PersistableModel\",\n      \"uniqueKey\": null\n    },\n    {\n      \"id\": \"65465432\",\n      \"creator\": \"test1\",\n      \"modifier\": \"XDM_Developer xxx\",\n      \"createTime\": 2023-12-06T09:15:29.556+0000,\n      \"lastUpdateTime\": 2023-12-06T09:15:29.556+0000,\n      \"rdmVersion\": 1,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"PersistableModel\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"modifier\": \"xdmAdmin\",\n        \"createTime\": 2023-12-01T01:25:21.000+0000,\n        \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"nameEn\": null,\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"PersistableModel\",\n      \"uniqueKey\": null\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
