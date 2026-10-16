# ShowLineage

血缘查询

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/entities/{{guid}}/lineage`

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
    required    string    path    资产guid
  --depth
    optional    integer    query    血缘链路长度，默认值5
  --direction
    optional    string    query    查询方向，取值范围：BOTH、IN、OUT。默认BOTH
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowLineage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowLineage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "guid": "value",
    "project_id": "value"
  },
  "query": {
    "depth": 1,
    "direction": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  base_entity_guid
    string    当前资产的guid
  guid_entity_map
    object    实体集合Map(String, OpenEntityHeader)
  relations.[N].from_entity_id
    string    血缘来源
  relations.[N].relationship_id
    string    关系id
  relations.[N].to_entity_id
    string    血缘流向
  referred_entities
    object    相关实体集合Map(String, OpenEntity)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "base_entity_guid": "c1cba918-24d3-4dc4-a65c-178e57b14458",
  "guid_entity_map": {
    "223d0579-cf6f-4439-950b-7372a0f1a5a2": {
      "attributes": {
        "create_time": 0,
        "description": "This temp entity was generated from DLF lineage service",
        "name": "flink_02",
        "owner": "userName",
        "qualified_name": "MRS_Flink_Job_001.flink_02@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace              -b88c445407b24283aa949f9833a38fd8",
        "security_level": null
      },
      "classification_names": [],
      "connection": null,
      "display_text": "flink_02",
      "guid": "223d0579-cf6f-4439-950b-7372a0f1a5a2",
      "tags": [],
      "type_name": "flink_table"
    },
    "c1cba918-24d3-4dc4-a65c-178e57b14458": {
      "attributes": {
        "create_time": 0,
        "description": "This temp entity was generated from DLF lineage service",
        "name": "flink_01",
        "owner": "userName",
        "qualified_name": "MRS_Flink_Job_001.flink_01@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace              -b88c445407b24283aa949f9833a38fd8",
        "security_level": null
      },
      "classification_names": [],
      "connection": null,
      "display_text": "flink_01",
      "guid": "c1cba918-24d3-4dc4-a65c-178e57b14458",
      "tags": [],
      "type_name": "flink_table"
    },
    "e2f63e6a-206d-4090-a032-7e038d507269": {
      "attributes": {
        "create_time": null,
        "description": "Workspace: kw_test",
        "inputs": [
          {
            "guid": "223d0579-cf6f-4439-950b-7372a0f1a5a2",
            "name": "flink_02",
            "typeName": "flink_table",
            "uniqueAttributes": {
              "qualifiedName": "MRS_Flink_Job_001.flink_02@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace              -b88c445407b24283aa949f9833a38fd8"
            }
          }
        ],
        "name": "MRS_Flink_Job_001",
        "outputs": [
          {
            "guid": "c1cba918-24d3-4dc4-a65c-178e57b14458",
            "name": "flink_01",
            "typeName": "flink_table",
            "uniqueAttributes": {
              "qualifiedName": "MRS_Flink_Job_001.flink_01@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace              -b88c445407b24283aa949f9833a38fd8"
            }
          }
        ],
        "owner": "userName",
        "qualified_name": "509207.42419233-b3f5-42b3-a314-336132c23328@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace              -1b59d3c777ad4d619b89eeac4f3cce87",
        "security_level": "l1"
      },
      "classification_names": [],
      "connection": null,
      "display_text": "MRS_Flink_Job_001",
      "guid": "e2f63e6a-206d-4090-a032-7e038d507269",
      "tags": [],
      "type_name": "flink_node"
    }
  },
  "referred_entities": {},
  "relations": [
    {
      "from_entity_id": "e2f63e6a-206d-4090-a032-7e038d507269",
      "relationship_id": "b5ec94b0-e779-49a8-adef-f6bbf46bf63c",
      "to_entity_id": "c1cba918-24d3-4dc4-a65c-178e57b14458"
    },
    {
      "from_entity_id": "223d0579-cf6f-4439-950b-7372a0f1a5a2",
      "relationship_id": "7a1b8777-3bd9-460a-b729-70d3d3bf3744",
      "to_entity_id": "e2f63e6a-206d-4090-a032-7e038d507269"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
