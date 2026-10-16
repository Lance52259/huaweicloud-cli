# ShowDatamapLineage

资产血缘接口，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/datamap/lineage/guid/{{guid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --guid
    required    string    path    资产guid
  --direction
    optional    string    query    血缘查询方向，默认值:BOTH。枚举值[IN OUT BOTH]
  --extend_process_data_flow
    optional    boolean    query    是否扩展数据，默认false
  --include_parent_entity
    optional    boolean    query    是否包含父类实体，默认false
  --related_entity_types
    optional    array<string>    query    关联实体类型，默认空
  --relationship_type_categories
    optional    array<string>    query    关联关系类型类别，默认空。血缘查询使用DATA_FLOW
  --relationship_types
    optional    array<string>    query    关联关系类型列表，默认空
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowDatamapLineage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowDatamapLineage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "guid": "value",
    "project_id": "value"
  },
  "query": {
    "direction": "value",
    "extend_process_data_flow": true,
    "include_parent_entity": true,
    "related_entity_types": [
      "value1"
    ],
    "relationship_type_categories": [
      "value1"
    ],
    "relationship_types": [
      "value1"
    ]
  }
}
```

```bash
hcloud DataArtsStudio ShowDatamapLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    查询命中总条数
  relationships.[N].relation_type_name
    string    关系类型。PARENT_CHILD,LOGICAL_PHYSICAL,PK_FK,DATA_FLOW,INSTANCE_OF,JOIN,IS_A,UP_DOWN,ASSOCIATION,WORK_FLOW
  relationships.[N].direction
    string    血缘流向，IN,OUT,BOTH
  relationships.[N].ep1_id
    string    节点一资产guid
  relationships.[N].ep1_type_name
    string    节点一资产类型
  relationships.[N].ep2_id
    string    节点二资产guid
  relationships.[N].ep2_type_name
    string    节点二资产类型
  relationships.[N].end1.version
    number    数据版本
  relationships.[N].end1.relationship_attributes
    object    关联关系属性，数据类型Map<String, Object>
  relationships.[N].end1.super_type_names.[N]
    array<string>    父类资产类型
  relationships.[N].end1.business_attributes
    object    业务属性，数据类型Map<String, Map<String, Object>>
  relationships.[N].end1.multi_attributes
    object    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  relationships.[N].end1.privilege_info.privileges.[N]
    array<string>    特权列表
  relationships.[N].end1.privilege_info.inherit_privileges.[N]
    array<string>    继承特权列表
  relationships.[N].end1.extended_attributes
    object    拓展属性，数据结构Map<String, Object>
  relationships.[N].end1.guid
    string    资产guid
  relationships.[N].end1.type_name
    string    资产类型名称
  relationships.[N].end1.type_display_name
    string    类型展示名称
  relationships.[N].end1.display_text
    string    展示名称
  relationships.[N].end1.attributes
    object    资产属性，Map<String, Object>
  relationships.[N].end1.updated_attributes.[N]
    array<string>    修改属性列表
  relationships.[N].end1.project_id
    string    项目id
  relationships.[N].end1.domain_id
    string    主账号id
  relationships.[N].end1.instance_id.[N]
    array<string>    实例化id
  relationships.[N].end1.workspace_id.[N]
    array<string>    空间id列表
  relationships.[N].end1.status
    string    状态
  relationships.[N].end1.created_by
    string    创建人
  relationships.[N].end1.updated_by
    string    修改人
  relationships.[N].end1.create_time
    string    创建时间
  relationships.[N].end1.update_time
    string    修改时间
  relationships.[N].end2.version
    number    数据版本
  relationships.[N].end2.relationship_attributes
    object    关联关系属性，数据类型Map<String, Object>
  relationships.[N].end2.super_type_names.[N]
    array<string>    父类资产类型
  relationships.[N].end2.business_attributes
    object    业务属性，数据类型Map<String, Map<String, Object>>
  relationships.[N].end2.multi_attributes
    object    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  relationships.[N].end2.privilege_info.privileges.[N]
    array<string>    特权列表
  relationships.[N].end2.privilege_info.inherit_privileges.[N]
    array<string>    继承特权列表
  relationships.[N].end2.extended_attributes
    object    拓展属性，数据结构Map<String, Object>
  relationships.[N].end2.guid
    string    资产guid
  relationships.[N].end2.type_name
    string    资产类型名称
  relationships.[N].end2.type_display_name
    string    类型展示名称
  relationships.[N].end2.display_text
    string    展示名称
  relationships.[N].end2.attributes
    object    资产属性，Map<String, Object>
  relationships.[N].end2.updated_attributes.[N]
    array<string>    修改属性列表
  relationships.[N].end2.project_id
    string    项目id
  relationships.[N].end2.domain_id
    string    主账号id
  relationships.[N].end2.instance_id.[N]
    array<string>    实例化id
  relationships.[N].end2.workspace_id.[N]
    array<string>    空间id列表
  relationships.[N].end2.status
    string    状态
  relationships.[N].end2.created_by
    string    创建人
  relationships.[N].end2.updated_by
    string    修改人
  relationships.[N].end2.create_time
    string    创建时间
  relationships.[N].end2.update_time
    string    修改时间
  relationships.[N].propagate_tag
    string    关系类型。NONE,ONE_TO_TWO,TWO_TO_ONE,BOTH
  relationships.[N].guid
    string    资产guid
  relationships.[N].type_name
    string    资产类型名称
  relationships.[N].type_display_name
    string    类型展示名称
  relationships.[N].display_text
    string    展示名称
  relationships.[N].attributes
    object    资产属性，Map<String, Object>
  relationships.[N].updated_attributes.[N]
    array<string>    修改属性列表
  relationships.[N].project_id
    string    项目id
  relationships.[N].domain_id
    string    主账号id
  relationships.[N].instance_id.[N]
    array<string>    实例id
  relationships.[N].workspace_id.[N]
    array<string>    空间id列表
  relationships.[N].status
    string    状态
  relationships.[N].created_by
    string    创建人
  relationships.[N].updated_by
    string    修改人
  relationships.[N].create_time
    string    创建时间
  relationships.[N].update_time
    string    修改时间
  relationship_types
    object    关系类型
  entities.[N].version
    number    数据版本
  entities.[N].relationship_attributes
    object    关联关系属性，数据类型Map<String, Object>
  entities.[N].super_type_names.[N]
    array<string>    父类资产类型
  entities.[N].business_attributes
    object    业务属性，数据类型Map<String, Map<String, Object>>
  entities.[N].multi_attributes
    object    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  entities.[N].privilege_info.privileges.[N]
    array<string>    特权列表
  entities.[N].privilege_info.inherit_privileges.[N]
    array<string>    继承特权列表
  entities.[N].extended_attributes
    object    拓展属性，数据结构Map<String, Object>
  entities.[N].guid
    string    资产guid
  entities.[N].type_name
    string    资产类型名称
  entities.[N].type_display_name
    string    类型展示名称
  entities.[N].display_text
    string    展示名称
  entities.[N].attributes
    object    资产属性，Map<String, Object>
  entities.[N].updated_attributes.[N]
    array<string>    修改属性列表
  entities.[N].project_id
    string    项目id
  entities.[N].domain_id
    string    主账号id
  entities.[N].instance_id.[N]
    array<string>    实例化id
  entities.[N].workspace_id.[N]
    array<string>    空间id列表
  entities.[N].status
    string    状态
  entities.[N].created_by
    string    创建人
  entities.[N].updated_by
    string    修改人
  entities.[N].create_time
    string    创建时间
  entities.[N].update_time
    string    修改时间
  entity_types
    object    实体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entities": [
    {
      "attributes": {
        "baseType": "Job",
        "catalogId": "catalog@cn-north-7",
        "createTime": "2024-01-03T10:17:17.924+00:00",
        "cronExp": "",
        "description": "BATCH",
        "id": 19424819,
        "name": "job_6757",
        "owner": "username",
        "path": "",
        "priority": 0,
        "qualifiedName": "19424819@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace-1b59d3c777ad4d619b89eeac4f3cce87",
        "scheduleType": "REAL_TIME"
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "job_6757"
        }
      },
      "create_time": "2024-01-03T10:12:07.391+00:00",
      "created_by": "username",
      "display_text": "job_6757",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "guid": "71e0b8d8-abc8-4cf0-94ba-e8e0e04c9b5a",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "multi_attributes": {
        "tags": []
      },
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "status": "ACTIVE",
      "super_type_names": [
        "base.Process",
        "base.Asset",
        "process.Job"
      ],
      "type_display_name": "作业",
      "type_name": "dlf.Job",
      "update_time": "2024-01-03T10:17:24.696+00:00",
      "updated_by": "username",
      "version": 5,
      "workspace_id": [
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "attributes": {
        "alias": "",
        "baseType": "Table",
        "catalogId": "catalog@cn-north-7",
        "comment": "",
        "dataConnectionId": [
          "3653cce08ed7433bad507a30d86f2f2c"
        ],
        "dataUpdateTime": 0,
        "databaseQName": "wk@dws.94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "ddlCreateTime": 1691478978133,
        "ddlUpdateTime": 1691478978133,
        "description": "",
        "hasIndexes": false,
        "hasRules": false,
        "hasTriggers": false,
        "isPartition": false,
        "lastAccessTime": 0,
        "location": "",
        "name": "wk_02",
        "orientation": "ROW",
        "owner": "dbadmin",
        "partitionCount": 0,
        "partitionKeyCount": 0,
        "partitionType": "",
        "path": "/wk/public",
        "publishStatus": "",
        "qualifiedName": "wk.public.wk_02@dws.94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "qualityScoreOverall": 0,
        "readFrequency": 0,
        "releaseStatus": "",
        "rowCounts": 0,
        "schemaQName": "wk.public@dws.94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "sourceId": "dws@94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "sourceName": "dws_nossl_4autotest_nomodify",
        "sourceType": "dws",
        "tableSize": 0,
        "tableType": "BASE TABLE",
        "totalFrequency": 0,
        "writeFrequency": 0
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "wk_02"
        }
      },
      "create_time": "2024-01-03T09:11:42.871+00:00",
      "created_by": "username",
      "display_text": "wk_02",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "guid": "0c0f000e-d7b2-4aab-956c-cdc8b07083c6",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "multi_attributes": {
        "classifications": [],
        "tags": []
      },
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "status": "ACTIVE",
      "super_type_names": [
        "base.DataAsset",
        "dataasset.Table",
        "base.DataSet",
        "base.Asset"
      ],
      "type_display_name": "数据表",
      "type_name": "dws.Table",
      "update_time": "2024-01-04T11:52:36.454+00:00",
      "updated_by": "username",
      "version": 2,
      "workspace_id": [
        "ae559f076ac14061921b6c6c331576c4",
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "attributes": {
        "baseType": "Schema",
        "catalogId": "catalog@cn-north-7",
        "dataConnectionId": [
          "3653cce08ed7433bad507a30d86f2f2c"
        ],
        "databaseQName": "wk@dws.94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "description": "gs_roach_stop_backup",
        "name": "public",
        "owner": "Ruby",
        "path": "/wk",
        "qualifiedName": "wk.public@dws.94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "sourceId": "dws@94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "sourceName": "dws_nossl_4autotest_nomodify",
        "sourceType": "dws"
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "public"
        }
      },
      "create_time": "2024-01-02T08:43:44.775+00:00",
      "created_by": "username",
      "display_text": "public",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "guid": "6a1510a9-f40c-477f-ae3a-638e592b6504",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "multi_attributes": {
        "tags": []
      },
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "status": "ACTIVE",
      "super_type_names": [
        "base.DataAsset",
        "dataasset.Schema",
        "base.Asset"
      ],
      "type_display_name": "模式",
      "type_name": "dws.Schema",
      "update_time": "2024-01-04T11:52:26.054+00:00",
      "updated_by": "username",
      "version": 3,
      "workspace_id": [
        "8f91082a19474825b2fee2147e9b464c",
        "ae559f076ac14061921b6c6c331576c4",
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "attributes": {
        "baseType": "Database",
        "catalogId": "catalog@cn-north-7",
        "comment": "",
        "dataConnectionId": [
          "3653cce08ed7433bad507a30d86f2f2c"
        ],
        "description": "",
        "encoding": "SQL_ASCII",
        "isTemplate": false,
        "name": "wk",
        "owner": "dbadmin",
        "path": "/",
        "qualifiedName": "wk@dws.94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "sourceId": "dws@94a1ad37-1bde-4919-8e93-712577a9c3b2",
        "sourceName": "dws_nossl_4autotest_nomodify",
        "sourceType": "dws"
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "wk"
        }
      },
      "create_time": "2024-01-02T08:43:44.726+00:00",
      "created_by": "username",
      "display_text": "wk",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "guid": "e10623fb-dbfc-4f43-bccc-33c68fb4c774",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "multi_attributes": {
        "tags": []
      },
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "status": "ACTIVE",
      "super_type_names": [
        "base.DataAsset",
        "base.Asset",
        "dataasset.Database"
      ],
      "type_display_name": "数据库",
      "type_name": "dws.Database",
      "update_time": "2024-01-04T11:52:25.995+00:00",
      "updated_by": "username",
      "version": 3,
      "workspace_id": [
        "8f91082a19474825b2fee2147e9b464c",
        "ae559f076ac14061921b6c6c331576c4",
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "attributes": {
        "args": null,
        "baseType": "Node",
        "catalogId": "catalog@cn-north-7",
        "connection": "a0b248d34ab84631872f46d46a44f0b2",
        "database": "wk",
        "description": "BATCH",
        "dirtyDataPath": null,
        "failPolicy": "EXIT",
        "failRetry": false,
        "maxRetryTime": null,
        "name": "xxxx",
        "nodeType": "dws_sql_node",
        "owner": "username",
        "path": null,
        "pollingTime": 20,
        "qualifiedName": "19424819.e2b86e34-3223-4332-ac24-c61f9af72e22@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace              -1b59d3c777ad4d619b89eeac4f3cce87",
        "retryInterval": null,
        "scriptPath": "8abfdb5a8cce4a43018cced3039200c2",
        "statement": "-- DWS sql \n-- ******************************************************************** --\n-- author: username\n-- create time: 2024/01/03 18:16:15 GMT+08:00\n-- ******************************************************************** --\nINSERT INTO wk_02 SELECT * FROM wk_01;",
        "statementOrScript": "SCRIPT",
        "timeout": 360
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "xxxx"
        }
      },
      "create_time": "2024-01-03T10:17:24.696+00:00",
      "created_by": "username",
      "display_text": "xxxx",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "guid": "806e2242-a579-4340-aed0-7c8f35ec52fa",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "multi_attributes": {
        "tags": []
      },
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "status": "ACTIVE",
      "super_type_names": [
        "base.Process",
        "dlf.Node",
        "base.Asset",
        "process.Node"
      ],
      "type_display_name": "节点",
      "type_name": "dlf.dws_sql",
      "update_time": "2024-01-03T10:17:24.696+00:00",
      "updated_by": "username",
      "version": 1,
      "workspace_id": [
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    }
  ],
  "entity_types": null,
  "relationship_types": null,
  "relationships": [
    {
      "create_time": "2024-01-03T09:11:42.871+00:00",
      "created_by": "username",
      "direction": "IN",
      "ep1_id": "0c0f000e-d7b2-4aab-956c-cdc8b07083c6",
      "ep1_type_name": "dws.Table",
      "ep2_id": "6a1510a9-f40c-477f-ae3a-638e592b6504",
      "ep2_type_name": "dws.Schema",
      "guid": "62c8a705-abeb-4d25-b974-854a6b97343c",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "propagate_tag": "NONE",
      "relation_type_name": "PARENT_CHILD",
      "status": "ACTIVE",
      "type_display_name": "数据表:模式",
      "type_name": "dataasset.tables_schema",
      "update_time": "2024-01-04T11:52:36.454+00:00",
      "updated_by": "username",
      "workspace_id": [
        "ae559f076ac14061921b6c6c331576c4",
        "8f91082a19474825b2fee2147e9b464c",
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "create_time": "2024-01-03T09:11:42.872+00:00",
      "created_by": "username",
      "direction": "IN",
      "ep1_id": "0c0f000e-d7b2-4aab-956c-cdc8b07083c6",
      "ep1_type_name": "dws.Table",
      "ep2_id": "e10623fb-dbfc-4f43-bccc-33c68fb4c774",
      "ep2_type_name": "dws.Database",
      "guid": "64d40028-10b9-41ed-811e-9c32689983eb",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "propagate_tag": "NONE",
      "relation_type_name": "PARENT_CHILD",
      "status": "ACTIVE",
      "type_display_name": "数据表:数据库",
      "type_name": "dataasset.tables_database",
      "update_time": "2024-01-04T11:52:36.454+00:00",
      "updated_by": "username",
      "workspace_id": [
        "ae559f076ac14061921b6c6c331576c4",
        "8f91082a19474825b2fee2147e9b464c",
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "attributes": {
        "__index": 1,
        "__key": null
      },
      "create_time": "2024-01-03T10:17:24.696+00:00",
      "created_by": "username",
      "direction": "OUT",
      "ep1_id": "71e0b8d8-abc8-4cf0-94ba-e8e0e04c9b5a",
      "ep1_type_name": "dlf.Job",
      "ep2_id": "806e2242-a579-4340-aed0-7c8f35ec52fa",
      "ep2_type_name": "dlf.dws_sql",
      "guid": "cfdd16e6-3827-4572-8b16-d200bb5fcc79",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "propagate_tag": "NONE",
      "relation_type_name": "PARENT_CHILD",
      "status": "ACTIVE",
      "type_display_name": "作业:节点",
      "type_name": "process.node_job",
      "update_time": "2024-01-03T10:17:24.696+00:00",
      "updated_by": "username",
      "workspace_id": [
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    },
    {
      "attributes": {
        "__index": 0,
        "__key": null
      },
      "create_time": "2024-01-03T10:17:34.823+00:00",
      "created_by": "username",
      "direction": "OUT",
      "ep1_id": "806e2242-a579-4340-aed0-7c8f35ec52fa",
      "ep1_type_name": "dlf.dws_sql",
      "ep2_id": "0c0f000e-d7b2-4aab-956c-cdc8b07083c6",
      "ep2_type_name": "dws.Table",
      "guid": "8ab58411-db50-477f-b0e8-3faacefb3216",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "propagate_tag": "NONE",
      "relation_type_name": "DATA_FLOW",
      "status": "ACTIVE",
      "type_display_name": "输出",
      "type_name": "base.process_dataset_outputs",
      "update_time": "2024-01-03T10:17:34.823+00:00",
      "updated_by": "username",
      "workspace_id": [
        "1b59d3c777ad4d619b89eeac4f3cce87"
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
