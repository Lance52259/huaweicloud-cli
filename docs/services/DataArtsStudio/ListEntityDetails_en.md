# ListEntityDetails

get entities infos

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/datamap/entities/guids`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance Id
  --[N]
    optional    array<string>    body    BatchGetEntityRequest
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListEntityDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListEntityDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListEntityDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  referred_entities
    object    Map<String, Entity>。key is guid and value is Entity object
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "attributes": {
        "alias": "",
        "approvalOwner": "",
        "autoCleanStatus": false,
        "autoIncrement": 0,
        "avgRowLength": 0,
        "baseType": "Table",
        "businessOwner": "",
        "catalogId": "catalog@cn-north-7",
        "comment": "",
        "createOption": "avg_row_length=458",
        "createTime": 1745287026,
        "dataConnectionId": [
          "7ca1a01103ef403887034edcf87dbb32"
        ],
        "dataFree": 0,
        "dataLength": 0,
        "dataUpdateTime": 1745287026,
        "databaseQName": "test@gbase.82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "ddlCreateTime": 1745287026,
        "ddlUpdateTime": 1745287026,
        "description": "",
        "engine": "EXPRESS",
        "indexLength": 0,
        "introduction": "",
        "isHidden": false,
        "lastAccessTime": 1745287026,
        "lifeCycle": 0,
        "name": "zptest003",
        "newPrimaryKeys": [],
        "owner": "hty",
        "path": "/test",
        "publishStatus": "",
        "qualifiedName": "test.zptest003@gbase.82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "qualityScoreOverall": 0,
        "readFrequency": 0,
        "releaseStatus": "",
        "rowCounts": 0,
        "rowFormat": "Compressed",
        "schemaQName": "",
        "sourceId": "gbase@82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceName": "gbase_test_2",
        "sourceType": "gbase",
        "tableCollation": "utf8_general_ci",
        "tableSize": 0,
        "tableSpace": "",
        "tableType": "BASE TABLE",
        "totalFrequency": 0,
        "version": 10,
        "writeFrequency": 0
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "zptest003"
        },
        "securityLevel": {
          "confidence": 0,
          "confirmed": false,
          "display_name": "normal",
          "name": "8a0e4aea8bb7081d018bb708772a0000",
          "slevel": 1
        }
      },
      "create_time": "2025-04-22T01:58:02.164+00:00",
      "created_by": "username",
      "display_text": "zptest003",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "guid": "22ec4538216a0ff22a2f336042c7e94b",
      "instance_id": [
        "dd97167b873d4a79b2aad54d4370a3bc"
      ],
      "multi_attributes": {
        "tags": []
      },
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "relationship_attributes": {
        "columns": [
          {
            "attributes": {
              "__index": 1,
              "__key": null
            },
            "entity": null,
            "guid": "b35671759741869926fa7edee2993cbd",
            "relationshipGuid": "d25a2abc7f826a8633d56b9df1e04954",
            "typeName": "dataasset.table_columns"
          },
          {
            "attributes": {
              "__index": 2,
              "__key": null
            },
            "entity": null,
            "guid": "a86073a85d1012fc36312b672614deae",
            "relationshipGuid": "ac31da43fd521e5726d7a5239343a9a9",
            "typeName": "dataasset.table_columns"
          },
          {
            "attributes": {
              "__index": 3,
              "__key": null
            },
            "entity": null,
            "guid": "712715ba7e539dce71f3591baf1d45f3",
            "relationshipGuid": "d51287bd450f2893b1738abf5109e978",
            "typeName": "dataasset.table_columns"
          }
        ],
        "database": {
          "attributes": {},
          "entity": null,
          "guid": "a1316df229ddf6bb7cd68bea77211ea6",
          "relationshipGuid": "9bc7b6cbd16505cac48c0882383d8fe7",
          "typeName": "dataasset.tables_database"
        },
        "partitionKeys": [
          {
            "attributes": {},
            "entity": null,
            "guid": "b35671759741869926fa7edee2993cbd",
            "relationshipGuid": "63d8f08ed807b67e438bbcd89f6358ee",
            "typeName": "dataasset.table_partition_keys"
          },
          {
            "attributes": {},
            "entity": null,
            "guid": "a86073a85d1012fc36312b672614deae",
            "relationshipGuid": "a4ea87572cbed46c13ef4a273f97216b",
            "typeName": "dataasset.table_partition_keys"
          },
          {
            "attributes": {},
            "entity": null,
            "guid": "712715ba7e539dce71f3591baf1d45f3",
            "relationshipGuid": "5731b9399b4b375c5f14d4feb70ef9b7",
            "typeName": "dataasset.table_partition_keys"
          }
        ]
      },
      "status": "ACTIVE",
      "super_type_names": [
        "base.DataAsset",
        "dataasset.Table",
        "base.DataSet",
        "base.Asset"
      ],
      "type_display_name": "Table",
      "type_name": "gbase.Table",
      "update_time": "2025-05-15T01:40:33.808+00:00",
      "updated_by": "username",
      "version": 2,
      "workspace_id": [
        "27edbfb4c0c04f9d8381e0f915e1df57"
      ]
    }
  ],
  "referred_entities": {
    "712715ba7e539dce71f3591baf1d45f3": {
      "attributes": {
        "alias": null,
        "approvalOwner": null,
        "baseType": "Column",
        "businessOwner": null,
        "catalogId": "catalog@cn-north-7",
        "characterName": "",
        "checkExpression": null,
        "collationName": "",
        "comment": "",
        "dataConnectionId": [
          "7ca1a01103ef403887034edcf87dbb32"
        ],
        "dataType": "tinyint",
        "defaultValue": null,
        "description": null,
        "isForeignKey": null,
        "isHidden": null,
        "isNullable": "YES",
        "isPartitionColumn": null,
        "isPrimaryKey": null,
        "name": "is_active",
        "ordinalNumber": 4,
        "owner": "hty",
        "path": "/test/zptest003",
        "publishStatus": null,
        "qualifiedName": "test.zptest003.is_active@gbase.82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceId": "gbase@82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceName": "gbase_test_2",
        "sourceType": "gbase",
        "type": "tinyint(1)"
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "is_active"
        }
      },
      "click_through": 0,
      "create_time": "2025-04-22T01:58:02.166+00:00",
      "created_by": "username",
      "display_text": "is_active",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "favorite_count": 0,
      "guid": "712715ba7e539dce71f3591baf1d45f3",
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
        "base.DataSet",
        "base.Asset",
        "dataasset.Column"
      ],
      "type_display_name": "Column",
      "type_name": "gbase.Column",
      "update_time": "2025-04-22T01:58:02.166+00:00",
      "updated_by": "username",
      "version": 1,
      "workspace_id": [
        "27edbfb4c0c04f9d8381e0f915e1df57"
      ]
    },
    "a1316df229ddf6bb7cd68bea77211ea6": {
      "attributes": {
        "approvalOwner": "",
        "baseType": "Database",
        "businessOwner": "",
        "catalogId": "catalog@cn-north-7",
        "characterSetName": "utf8",
        "collationName": "utf8_general_ci",
        "comment": "",
        "dataConnectionId": [
          "7ca1a01103ef403887034edcf87dbb32"
        ],
        "description": "",
        "isHidden": false,
        "name": "test",
        "owner": "hty",
        "path": "/",
        "qualifiedName": "test@gbase.82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceId": "gbase@82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceName": "gbase_test_2",
        "sourceType": "gbase",
        "sqlPath": ""
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "test"
        }
      },
      "click_through": 5,
      "create_time": "2025-04-22T01:56:19.019+00:00",
      "created_by": "username",
      "display_text": "test",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "favorite_count": 0,
      "guid": "a1316df229ddf6bb7cd68bea77211ea6",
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
      "type_display_name": "Database",
      "type_name": "gbase.Database",
      "update_time": "2025-05-14T07:56:02.851+00:00",
      "updated_by": "username",
      "version": 1,
      "workspace_id": [
        "27edbfb4c0c04f9d8381e0f915e1df57"
      ]
    },
    "a86073a85d1012fc36312b672614deae": {
      "attributes": {
        "alias": null,
        "approvalOwner": null,
        "baseType": "Column",
        "businessOwner": null,
        "catalogId": "catalog@cn-north-7",
        "characterName": "",
        "checkExpression": null,
        "collationName": "",
        "comment": "",
        "dataConnectionId": [
          "7ca1a01103ef403887034edcf87dbb32"
        ],
        "dataType": "date",
        "defaultValue": null,
        "description": null,
        "isForeignKey": null,
        "isHidden": null,
        "isNullable": "YES",
        "isPartitionColumn": null,
        "isPrimaryKey": null,
        "name": "birthdate",
        "ordinalNumber": 3,
        "owner": "hty",
        "path": "/test/zptest003",
        "publishStatus": null,
        "qualifiedName": "test.zptest003.birthdate@gbase.82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceId": "gbase@82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceName": "gbase_test_2",
        "sourceType": "gbase",
        "type": "date"
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "birthdate"
        }
      },
      "click_through": 0,
      "create_time": "2025-04-22T01:58:02.166+00:00",
      "created_by": "username",
      "display_text": "birthdate",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "favorite_count": 0,
      "guid": "a86073a85d1012fc36312b672614deae",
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
        "base.DataSet",
        "base.Asset",
        "dataasset.Column"
      ],
      "type_display_name": "Column",
      "type_name": "gbase.Column",
      "update_time": "2025-04-22T01:58:02.166+00:00",
      "updated_by": "username",
      "version": 1,
      "workspace_id": [
        "27edbfb4c0c04f9d8381e0f915e1df57"
      ]
    },
    "b35671759741869926fa7edee2993cbd": {
      "attributes": {
        "alias": null,
        "approvalOwner": null,
        "baseType": "Column",
        "businessOwner": null,
        "catalogId": "catalog@cn-north-7",
        "characterName": "utf8",
        "checkExpression": null,
        "collationName": "utf8_general_ci",
        "comment": "",
        "dataConnectionId": [
          "7ca1a01103ef403887034edcf87dbb32"
        ],
        "dataType": "varchar",
        "defaultValue": null,
        "description": null,
        "isForeignKey": null,
        "isHidden": null,
        "isNullable": "NO",
        "isPartitionColumn": null,
        "isPrimaryKey": null,
        "name": "email",
        "ordinalNumber": 2,
        "owner": "hty",
        "path": "/test/zptest003",
        "publishStatus": null,
        "qualifiedName": "test.zptest003.email@gbase.82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceId": "gbase@82a0c3b3-adeb-4954-912a-d7c5e6d4adbe",
        "sourceName": "gbase_test_2",
        "sourceType": "gbase",
        "type": "varchar(100)"
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "email"
        }
      },
      "click_through": 0,
      "create_time": "2025-04-22T01:58:02.165+00:00",
      "created_by": "username",
      "display_text": "email",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "extended_attributes": {},
      "favorite_count": 0,
      "guid": "b35671759741869926fa7edee2993cbd",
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
        "base.DataSet",
        "base.Asset",
        "dataasset.Column"
      ],
      "type_display_name": "Column",
      "type_name": "gbase.Column",
      "update_time": "2025-04-22T01:58:02.165+00:00",
      "updated_by": "username",
      "version": 1,
      "workspace_id": [
        "27edbfb4c0c04f9d8381e0f915e1df57"
      ]
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
