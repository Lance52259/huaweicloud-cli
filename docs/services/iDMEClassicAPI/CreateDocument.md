# CreateDocument

本接口用于在指定数据模型下创建结构化文档。结构化文档是工业数据管理中用于承载设计说明书、工艺卡片、BOM清单等工业文档的载体，支持目录（directory）、Page文档（pageDocument）、Board文档（boardDocument）、Mind文档（mindDocument）、Draw文档（drawDocument）等多种文档类型。
- 创建结构化文档时，需指定文档标题和文档类型。
- 如需将文档关联到具体的数据模型实例，可通过instance_id参数指定实例ID。
- 如需将文档挂载到指定目录下，可通过parent_document_id参数指定父文档ID。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/structured-doc/documents`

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
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
  --params.create_user_id
    optional    string    body    **参数解释：**
    
    创建者ID，用于指定文档的创建者。
    若不指定，默认使用当前调用者ID。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    当前调用者ID。
  --params.document_id
    optional    string    body    **参数解释：**
    
    KooPage文档ID，用于关联已有的KooPage文档。
    若创建新文档，可不指定。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.id
    optional    string    body    **参数解释：**
    
    文档ID，用于指定自定义文档唯一标识。
    若不指定，系统会自动生成。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.instance_id
    optional    string    body    **参数解释：**
    
    实例ID，用于将结构化文档关联到指定的数据模型实例。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.model_name
    optional    string    body    **参数解释：**
    
    模型名称，用于指定文档关联的数据模型名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.modifier
    optional    string    body    **参数解释：**
    
    更新者账号，用于指定文档的最后更新者信息。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.organization_id
    optional    string    body    **参数解释：**
    
    团队ID，用于指定文档所属的团队组织。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.parent_document_id
    optional    string    body    **参数解释：**
    
    父文档ID，用于指定文档的父级目录。
    若指定，创建的文档将作为该父文档的子文档。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.template_id
    optional    string    body    **参数解释：**
    
    模板ID，用于指定文档创建时所使用的模板。
    若指定模板，创建的文档将继承模板的格式和内容。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.title
    optional    string    body    **参数解释：**
    
    文档标题，用于标识结构化文档的名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.type
    optional    string    body    **参数解释：**
    
    文档类型，指定结构化文档的类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - directory：目录，用于组织和管理文档层级结构。
    - pageDocument：Page文档，适用于富文本编辑场景，如设计说明书、技术文档等。
    - boardDocument：Board文档，适用于白板协作场景，如工艺评审、方案讨论等。
    - mindDocument：Mind文档，适用于思维导图场景，如产品结构分析、流程梳理等。
    - drawDocument：Draw文档，适用于绘图场景，如工艺流程图、设备布局图等。
    
    **默认取值：**
    
    不涉及。
  --params.wiki_id
    optional    string    body    **参数解释：**
    
    知识库ID，用于指定文档所属的知识库。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI CreateDocument --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI CreateDocument --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "create_user_id": "string",
      "document_id": "string",
      "id": "string",
      "instance_id": "string",
      "model_name": "string",
      "modifier": "string",
      "organization_id": "string",
      "parent_document_id": "string",
      "template_id": "string",
      "title": "string",
      "type": "string",
      "wiki_id": "string"
    }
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
hcloud iDMEClassicAPI CreateDocument --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].creator
    string    **参数解释：**
    
    创建者账号，标识创建该文档的用户。
    
    **取值范围：**
    
    不涉及。
  data.[N].createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmVersion
    integer    **参数解释：**
    
    系统版本号，用于数据版本控制。
    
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
    
    扩展类型，标识对象的扩展类别。
    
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
  data.[N].className
    string    **参数解释：**
    
    类名，标识对象的Java类名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].clazz
    string    **参数解释：**
    
    类名，标识对象的类类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].id
    string    **参数解释：**
    
    唯一标识，系统生成的文档主键ID。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].document_id
    string    **参数解释：**
    
    KooPage文档ID，系统生成的KooPage文档唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].title
    string    **参数解释：**
    
    文档标题。
    
    **取值范围：**
    
    不涉及。
  data.[N].type
    string    **参数解释：**
    
    文档类型。
    
    **取值范围：**
    
    - directory：目录。
    - pageDocument：Page文档。
    - boardDocument：Board文档。
    - mindDocument：Mind文档。
    - drawDocument：Draw文档。
  data.[N].template_id
    string    **参数解释：**
    
    模板ID。
    
    **取值范围：**
    
    不涉及。
  data.[N].organization_id
    string    **参数解释：**
    
    团队ID。
    
    **取值范围：**
    
    不涉及。
  data.[N].wiki_id
    string    **参数解释：**
    
    知识库ID。
    
    **取值范围：**
    
    不涉及。
  data.[N].parent_document_id
    string    **参数解释：**
    
    父文档ID。
    
    **取值范围：**
    
    不涉及。
  data.[N].instance.id
    string    **参数解释：**
    
    唯一标识，标识关联实例的主键ID。
    
    **默认取值：**
    
    不涉及。
  data.[N].instance.clazz
    string    **参数解释：**
    
    类名，标识关联实例的类类型。
    
    **默认取值：**
    
    不涉及。
  data.[N].model_name
    string    **参数解释：**
    
    模型名称，标识文档关联的数据模型名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  data.[N].create_user_id
    string    **参数解释：**
    
    创建者ID，标识创建该文档的用户ID。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  data.[N].modifier
    string    **参数解释：**
    
    更新者账号，标识最后更新该文档的用户。
    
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
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"creator\": \"XDM_Developer 93172bbfd0f64437956d4c9de9345386\",\n      \"createTime\": 2025-01-15T07:25:51.668+0000,\n      \"lastUpdateTime\": 2025-01-15T07:25:51.668+0000,\n      \"rdmVersion\": 1,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"StructuredDoc\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"modifier\": \"xdmAdmin\",\n        \"createTime\": 2024-11-13T08:27:59.903+0000,\n        \"lastUpdateTime\": 2024-11-13T08:27:59.903+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"nameEn\": null,\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"StructuredDoc\",\n      \"clazz\": \"StructuredDoc\",\n      \"id\": \"721022465261703168\",\n      \"document_id\": \"d24cad08-c0b2-449d-9dce-924392b67bf8\",\n      \"title\": \"myTitle\",\n      \"type\": \"pageDocument\",\n      \"template_id\": null,\n      \"organization_id\": \"65cd6c5df4c84bdeb50dbfc7136cab7c\",\n      \"wiki_id\": \"a962e2d821c44bfdb65d33aa429c930uatwiki\",\n      \"parent_document_id\": \"a962e2d821c44bfdb65d33aa429c930uatwiki\",\n      \"instance_id\": \"1\",\n      \"model_name\": \"StructuredDocableModel\",\n      \"create_user_id\": \"93172bbfd0f64437956d4c9de9345386\",\n      \"modifier\": \"XDM_Developer 93172bbfd0f64437956d4c9de9345386\"\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
