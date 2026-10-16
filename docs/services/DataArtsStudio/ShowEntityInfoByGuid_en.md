# ShowEntityInfoByGuid

This API is used to obtain the details of an asset (table) based on its GUID. The table details include the column information. You can also obtain the column information based on the column GUID.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/asset/entities/{{guid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --guid
    required    string    path    Asset GUID
```

## Examples

```bash
hcloud DataArtsStudio ShowEntityInfoByGuid --cli-profile=profileName --project_id=value --workspace=value --guid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  entity.attributes
    object    Attributes, which can be obtained using Map<String, Object>
  entity.connection.guid
    string    Associated GUID
  entity.connection.display_text
    string    Displayed text
  entity.connection.type_name
    string    Type name
  entity.connection.connection_type
    string    Connection type
  entity.connection.qualified_name
    string    Qualified name
  entity.create_time
    number    Creation time
  entity.created_by
    string    Creator
  entity.display_text
    string    Asset name
  entity.guid
    string    Asset GUID
  entity.relationship_attributes
    object    Related attributes, which can be obtained using Map<String, Object>
  entity.type_name
    string    Asset type
  entity.updated_by
    string    User who updates the asset
  entity.update_time
    number    Update time
  entity.tags.[N].name
    string    Asset name
  entity.tags.[N].dexcription
    object    Tag description
  entity.tags.[N].display_text
    string    Tag name
  entity.tags.[N].relation_guid
    string    Associated GUID
  entity.tags.[N].tag_guid
    string    GUID associated with the tag
  entity.classification_names.[N]
    array<string>    Classification names, which can be obtained using List<String>
  referred_entities
    object    Referenced entity, which can be obtained using Map<String, OpenEntity>
```

## Output Examples

### Successful response example (HTTP 200)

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
      "name": "Name",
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
    "display_text": "Name",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
