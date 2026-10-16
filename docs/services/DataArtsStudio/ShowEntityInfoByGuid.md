# ShowEntityInfoByGuid

根据表guid可以获取表的详情信息，表的详情信息包含column的信息，也可以根据column的guid直接获取column的信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/asset/entities/{{guid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --guid
    required    string    path    资产的guid
```

## 请求示例

```bash
hcloud DataArtsStudio ShowEntityInfoByGuid --cli-profile=profileName --project_id=value --workspace=value --guid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  entity.attributes
    object    属性Map<String, Object>
  entity.connection.guid
    string    关联guid
  entity.connection.display_text
    string    显示内容
  entity.connection.type_name
    string    类型名称
  entity.connection.connection_type
    string    连接类型
  entity.connection.qualified_name
    string    限定名称
  entity.create_time
    number    创建时间
  entity.created_by
    string    创建人
  entity.display_text
    string    资产的名称
  entity.guid
    string    资产guid
  entity.relationship_attributes
    object    相关的属性 Map<String, Object>
  entity.type_name
    string    资产类型
  entity.updated_by
    string    更新人
  entity.update_time
    number    更新时间
  entity.tags.[N].name
    string    资产名称
  entity.tags.[N].dexcription
    object    标签描述
  entity.tags.[N].display_text
    string    标签的名称
  entity.tags.[N].relation_guid
    string    关联的guid
  entity.tags.[N].tag_guid
    string    标签关联的guid
  entity.classification_names.[N]
    array<string>    分类名称 List<String>
  referred_entities
    object    引用实体 Map<String, OpenEntity>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entity": {
    "attributes": {
      "alias": "",
      "code": "d96c8f4e-7f59-4313-bed2-b68ef60e31b9",
      "createTime": 1661908856022,
      "dataMaintainOwner": null,
      "dataMonitorOwner": null,
      "definition": null,
      "description": "",
      "hasValueList": false,
      "length": 0,
      "linkedStandardType": null,
      "name": "姓名",
      "nameEng": "name",
      "owner": "",
      "parameters": null,
      "propertyType": "DIM",
      "qualified_name": "subject_area_group.subject_area.object.dli_table.name@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
      "rule": null,
      "ruleOwner": null,
      "securityLevel": null,
      "selfDefinedFields": null,
      "standardClassify": null,
      "standardCode": null,
      "synonyms": null,
      "type": "STRING",
      "updateTime": 1661908856022,
      "valueExample": null,
      "valueScope": null,
      "workspaceId": "61aa10df45e54431a1901cb3527adab8"
    },
    "classification_names": null,
    "connection": null,
    "create_time": 1661908450270,
    "created_by": "ei_dayu_y00321344_01",
    "display_text": "姓名",
    "guid": "d05187d0-adb0-4953-8239-eedb88c21b30",
    "relationship_attributes": {
      "entity": {
        "display_text": null,
        "guid": "a970c4fb-ac97-4339-95e6-944912c58a2b",
        "relationship_attributes": null,
        "relationship_guid": null,
        "type_name": null
      },
      "tableColumn": {
        "display_text": null,
        "guid": "6e02fcf2-7e66-4a32-bded-1d98790a4397",
        "relationship_attributes": null,
        "relationship_guid": null,
        "type_name": null
      },
      "tags": []
    },
    "tags": [],
    "type_name": "BusinessLogicEntityColumn",
    "update_time": 1661908450270,
    "updated_by": "ei_dayu_y00321344_01"
  },
  "referred_entities": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
