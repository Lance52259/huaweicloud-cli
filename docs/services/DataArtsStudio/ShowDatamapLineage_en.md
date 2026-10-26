# ShowDatamapLineage

entity lineage

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/datamap/lineage/guid/{{guid}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --guid
    required    string    path    guid
  --direction
    optional    string    query    lineage direction,default value:BOTH, enum:IN OUT BOTH
  --extend_process_data_flow
    optional    boolean    query    is extend process dataFlow, default value:false
  --include_parent_entity
    optional    boolean    query    is include parent entity,default value:false
  --related_entity_types
    optional    array<string>    query    related entity types
  --relationship_type_categories
    optional    array<string>    query    relationship type, value:DATA_FLOW
  --relationship_types
    optional    array<string>    query    relationship types
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowDatamapLineage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowDatamapLineage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowDatamapLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    result num
  relationships.[N].relation_type_name
    string    relation_type_name,values:PARENT_CHILD,LOGICAL_PHYSICAL,PK_FK,DATA_FLOW,INSTANCE_OF,JOIN,IS_A,UP_DOWN,ASSOCIATION,WORK_FLOW
  relationships.[N].direction
    string    lineage direction,values:IN,OUT,BOTH
  relationships.[N].ep1_id
    string    entity1 guid
  relationships.[N].ep1_type_name
    string    entity1 type
  relationships.[N].ep2_id
    string    entity2 guid
  relationships.[N].ep2_type_name
    string    entity2 type
  relationships.[N].end1.version
    number    version
  relationships.[N].end1.relationship_attributes
    object    relationship attributes
  relationships.[N].end1.super_type_names.[N]
    array<string>    super type names
  relationships.[N].end1.business_attributes
    object    business attributes
  relationships.[N].end1.multi_attributes
    object    multi attributes
  relationships.[N].end1.privilege_info.privileges.[N]
    array<string>    privileges
  relationships.[N].end1.privilege_info.inherit_privileges.[N]
    array<string>    inherit privileges
  relationships.[N].end1.extended_attributes
    object    extended attributes
  relationships.[N].end1.guid
    string    guid
  relationships.[N].end1.type_name
    string    type name
  relationships.[N].end1.type_display_name
    string    type display name
  relationships.[N].end1.display_text
    string    display text
  relationships.[N].end1.attributes
    object    attributes
  relationships.[N].end1.updated_attributes.[N]
    array<string>    updated attributes
  relationships.[N].end1.project_id
    string    project id
  relationships.[N].end1.domain_id
    string    domain id
  relationships.[N].end1.instance_id.[N]
    array<string>    instance id
  relationships.[N].end1.workspace_id.[N]
    array<string>    workspace id
  relationships.[N].end1.status
    string    status
  relationships.[N].end1.created_by
    string    createdBy
  relationships.[N].end1.updated_by
    string    updatedBy
  relationships.[N].end1.create_time
    string    createTime
  relationships.[N].end1.update_time
    string    updateTime
  relationships.[N].end2.version
    number    version
  relationships.[N].end2.relationship_attributes
    object    relationship attributes
  relationships.[N].end2.super_type_names.[N]
    array<string>    super type names
  relationships.[N].end2.business_attributes
    object    business attributes
  relationships.[N].end2.multi_attributes
    object    multi attributes
  relationships.[N].end2.privilege_info.privileges.[N]
    array<string>    privileges
  relationships.[N].end2.privilege_info.inherit_privileges.[N]
    array<string>    inherit privileges
  relationships.[N].end2.extended_attributes
    object    extended attributes
  relationships.[N].end2.guid
    string    guid
  relationships.[N].end2.type_name
    string    type name
  relationships.[N].end2.type_display_name
    string    type display name
  relationships.[N].end2.display_text
    string    display text
  relationships.[N].end2.attributes
    object    attributes
  relationships.[N].end2.updated_attributes.[N]
    array<string>    updated attributes
  relationships.[N].end2.project_id
    string    project id
  relationships.[N].end2.domain_id
    string    domain id
  relationships.[N].end2.instance_id.[N]
    array<string>    instance id
  relationships.[N].end2.workspace_id.[N]
    array<string>    workspace id
  relationships.[N].end2.status
    string    status
  relationships.[N].end2.created_by
    string    createdBy
  relationships.[N].end2.updated_by
    string    updatedBy
  relationships.[N].end2.create_time
    string    createTime
  relationships.[N].end2.update_time
    string    updateTime
  relationships.[N].propagate_tag
    string    lineage taype,values:NONE,ONE_TO_TWO,TWO_TO_ONE,BOTH
  relationships.[N].guid
    string    guid
  relationships.[N].type_name
    string    type name
  relationships.[N].type_display_name
    string    type display name
  relationships.[N].display_text
    string    display text
  relationships.[N].attributes
    object    attributes,Map<String,Object>
  relationships.[N].updated_attributes.[N]
    array<string>    updated attributes
  relationships.[N].project_id
    string    projectId
  relationships.[N].domain_id
    string    domainId
  relationships.[N].instance_id.[N]
    array<string>    instanceIds
  relationships.[N].workspace_id.[N]
    array<string>    workspaceIds
  relationships.[N].status
    string    status
  relationships.[N].created_by
    string    createdBy
  relationships.[N].updated_by
    string    updatedBy
  relationships.[N].create_time
    string    createTime
  relationships.[N].update_time
    string    updateTime
  relationship_types
    object    relationship types
  entities.[N].version
    number    version
  entities.[N].relationship_attributes
    object    relationship attributes
  entities.[N].super_type_names.[N]
    array<string>    super type names
  entities.[N].business_attributes
    object    business attributes
  entities.[N].multi_attributes
    object    multi attributes
  entities.[N].privilege_info.privileges.[N]
    array<string>    privileges
  entities.[N].privilege_info.inherit_privileges.[N]
    array<string>    inherit privileges
  entities.[N].extended_attributes
    object    extended attributes
  entities.[N].guid
    string    guid
  entities.[N].type_name
    string    type name
  entities.[N].type_display_name
    string    type display name
  entities.[N].display_text
    string    display text
  entities.[N].attributes
    object    attributes
  entities.[N].updated_attributes.[N]
    array<string>    updated attributes
  entities.[N].project_id
    string    project id
  entities.[N].domain_id
    string    domain id
  entities.[N].instance_id.[N]
    array<string>    instance id
  entities.[N].workspace_id.[N]
    array<string>    workspace id
  entities.[N].status
    string    status
  entities.[N].created_by
    string    createdBy
  entities.[N].updated_by
    string    updatedBy
  entities.[N].create_time
    string    createTime
  entities.[N].update_time
    string    updateTime
  entity_types
    object    entity types
```

## Output Examples

### Successful response example (HTTP 200)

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
      "type_display_name": "job",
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
      "type_display_name": "table",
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
      "type_display_name": "model",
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
      "type_display_name": "table",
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
        "qualifiedName": "19424819.e2b86e34-3223-4332-ac24-c61f9af72e22@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace-1b59d3c777ad4d619b89eeac4f3cce87",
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
      "type_display_name": "node",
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
      "type_display_name": "test",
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
      "type_display_name": "test",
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
      "type_display_name": "node",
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
      "type_display_name": "out",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
