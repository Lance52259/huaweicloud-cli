# ShowBusinessAssets

This API is used to query logical assets.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/business-assets/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --limit
    required    integer    body    Maximum number of assets to be returned
  --offset
    required    integer    body    Query offset
  --query
    required    string    body    Keyword used for the query
  --search_all_attributes
    required    boolean    body    Whether to query all attributes by keyword. Value **true** means to query all attributes, and value **false** means to query only the name description.
  --type
    required    string    body    Query type
  --guid
    optional    string    body    GUID of the node on which you are to perform a query
  --tags
    optional    object    body    Tag information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowBusinessAssets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowBusinessAssets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowBusinessAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of logical assets
  assets.[N].attributes
    object    Attributes, which can be obtained using Map<String, Object>
  assets.[N].connection.guid
    string    Associated GUID
  assets.[N].connection.display_text
    string    Displayed text
  assets.[N].connection.type_name
    string    Type name
  assets.[N].connection.connection_type
    string    Connection type
  assets.[N].connection.qualified_name
    string    Qualified name
  assets.[N].create_time
    number    Creation time
  assets.[N].created_by
    string    Creator
  assets.[N].display_text
    string    Asset name
  assets.[N].guid
    string    Asset GUID
  assets.[N].relationship_attributes
    object    Related attributes, which can be obtained using Map<String, Object>
  assets.[N].type_name
    string    Asset type
  assets.[N].updated_by
    string    User who updates the asset
  assets.[N].update_time
    number    Update time
  assets.[N].tags.[N].name
    string    Asset name
  assets.[N].tags.[N].dexcription
    object    Tag description
  assets.[N].tags.[N].display_text
    string    Tag name
  assets.[N].tags.[N].relation_guid
    string    Associated GUID
  assets.[N].tags.[N].tag_guid
    string    GUID associated with the tag
  assets.[N].classification_names.[N]
    array<string>    Classification names, which can be obtained using List<String> classificationNames
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assets": [
    {
      "attributes": {
        "alias": null,
        "code": "53f31e71-512a-41d8-81d8-7c49ce68d7b3",
        "createTime": 1661908856018,
        "dataClassify": "BASE_DATA",
        "description": "None",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
