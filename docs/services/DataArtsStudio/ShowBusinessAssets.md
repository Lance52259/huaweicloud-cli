# ShowBusinessAssets

业务资产查询接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/business-assets/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    required    integer    body    查询返回数目
  --offset
    required    integer    body    查询偏移量
  --query
    required    string    body    查询关键字
  --search_all_attributes
    required    boolean    body    关键字查询是否匹配所有属性，true为查询所有属性，false为仅查询名称描述
  --type
    required    string    body    查询类型
  --guid
    optional    string    body    查询节点的guid
  --tags
    optional    object    body    标签信息 Set<String>
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowBusinessAssets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowBusinessAssets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "guid": "value",
    "limit": 1,
    "offset": 1,
    "query": "value",
    "search_all_attributes": true,
    "tags": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowBusinessAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    业务资产总数
  assets.[N].attributes
    object    属性Map<String, Object>
  assets.[N].connection.guid
    string    关联guid
  assets.[N].connection.display_text
    string    显示内容
  assets.[N].connection.type_name
    string    类型名称
  assets.[N].connection.connection_type
    string    连接类型
  assets.[N].connection.qualified_name
    string    限定名称
  assets.[N].create_time
    number    创建时间
  assets.[N].created_by
    string    创建人
  assets.[N].display_text
    string    资产的名称
  assets.[N].guid
    string    资产guid
  assets.[N].relationship_attributes
    object    相关的属性 Map<String, Object>
  assets.[N].type_name
    string    资产类型
  assets.[N].updated_by
    string    更新人
  assets.[N].update_time
    number    更新时间
  assets.[N].tags.[N].name
    string    资产名称
  assets.[N].tags.[N].dexcription
    object    标签描述
  assets.[N].tags.[N].display_text
    string    标签的名称
  assets.[N].tags.[N].relation_guid
    string    关联的guid
  assets.[N].tags.[N].tag_guid
    string    标签关联的guid
  assets.[N].classification_names.[N]
    array<string>    分类 List<String> classificationNames
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assets": [
    {
      "attributes": {
        "alias": null,
        "code": "53f31e71-512a-41d8-81d8-7c49ce68d7b3",
        "createTime": 1661908856018,
        "dataClassify": "BASE_DATA",
        "description": "无",
        "fields": [
          {
            "guid": "d05187d0-adb0-4953-8239-eedb88c21b30",
            "type_name": "BusinessLogicEntityColumn"
          },
          {
            "guid": "d75821b5-ef73-4650-ac4e-340b255db412",
            "type_name": "BusinessLogicEntityColumn"
          },
          {
            "guid": "cd7e8939-50f7-4096-b4e4-9f7b73167a97",
            "type_name": "BusinessLogicEntityColumn"
          }
        ],
        "name": "dli_table",
        "nameEng": "dli_table",
        "owner": "",
        "parameters": null,
        "publishStatus": null,
        "qualified_name": "subject_area_group.subject_area.object.dli_table@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "securityLevel": null,
        "selfDefinedFields": null,
        "tables": [
          {
            "guid": "d99a8270-63b5-4252-ad37-8cebe7530a73",
            "name": "dli_table",
            "type_name": "dli_table_managed",
            "uniqueAttributes": {
              "qualifiedName": "cbu_training.dli_table@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8"
            }
          }
        ],
        "updateTime": 1661908856018,
        "workspaceId": "61aa10df45e54431a1901cb3527adab8"
      },
      "classification_names": null,
      "connection": null,
      "create_time": 1661908450270,
      "created_by": "ei_dayu_y00321344_01",
      "display_text": "dli_table",
      "guid": "a970c4fb-ac97-4339-95e6-944912c58a2b",
      "relationship_attributes": {
        "catelog": {
          "display_text": null,
          "guid": "7fbed9da-331d-4695-b8fa-5587605f37e4",
          "relationship_attributes": null,
          "relationship_guid": null,
          "type_name": null
        },
        "fields": [
          {
            "display_text": null,
            "guid": "d05187d0-adb0-4953-8239-eedb88c21b30",
            "relationship_attributes": null,
            "relationship_guid": null,
            "type_name": null
          },
          {
            "display_text": null,
            "guid": "d75821b5-ef73-4650-ac4e-340b255db412",
            "relationship_attributes": null,
            "relationship_guid": null,
            "type_name": null
          },
          {
            "display_text": null,
            "guid": "cd7e8939-50f7-4096-b4e4-9f7b73167a97",
            "relationship_attributes": null,
            "relationship_guid": null,
            "type_name": null
          }
        ],
        "tables": [
          {
            "display_text": null,
            "guid": "d99a8270-63b5-4252-ad37-8cebe7530a73",
            "relationship_attributes": null,
            "relationship_guid": null,
            "type_name": null
          }
        ],
        "tags": []
      },
      "tags": null,
      "type_name": "BusinessLogicEntity",
      "update_time": 1661908450270,
      "updated_by": "ei_dayu_y00321344_01"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
