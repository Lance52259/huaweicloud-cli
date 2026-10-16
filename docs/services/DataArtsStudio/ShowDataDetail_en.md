# ShowDataDetail

entitiy detail

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/datamap/entities/guid/{{guid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --guid
    required    string    path    guid
  --ignore_relationships
    optional    boolean    query    is ignore relationships,default value:false
```

## Examples

```bash
hcloud DataArtsStudio ShowDataDetail --cli-profile=profileName --project_id=value --instance=value --guid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  entity.version
    number    version
  entity.relationship_attributes
    object    relationship attributes
  entity.super_type_names.[N]
    array<string>    super type names
  entity.business_attributes
    object    business attributes
  entity.multi_attributes
    object    multi attributes
  entity.privilege_info.privileges.[N]
    array<string>    privileges
  entity.privilege_info.inherit_privileges.[N]
    array<string>    inherit privileges
  entity.extended_attributes
    object    extended attributes
  entity.guid
    string    guid
  entity.type_name
    string    type name
  entity.type_display_name
    string    type display name
  entity.display_text
    string    display text
  entity.attributes
    object    attributes
  entity.updated_attributes.[N]
    array<string>    updated attributes
  entity.project_id
    string    project id
  entity.domain_id
    string    domain id
  entity.instance_id.[N]
    array<string>    instance id
  entity.workspace_id.[N]
    array<string>    workspace id
  entity.status
    string    status
  entity.created_by
    string    createdBy
  entity.updated_by
    string    updatedBy
  entity.create_time
    string    createTime
  entity.update_time
    string    updateTime
  referred_entities
    object    referred_ entities,Map<String, Entity>
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entity": {
    "attributes": {
      "baseType": "Source",
      "catalogId": "",
      "click_through": 10,
      "clusterId": "",
      "createTime": "2022-12-09T01:59:42.319+00:00",
      "description": "This temp entity was generated from DLF lineage service",
      "favorites_count": 0,
      "host": "",
      "id": "f9338475eb8c4cbda61b85c05908a432",
      "is_favorite": 0,
      "name": "dws_4autotest1_nomodify",
      "owner": "username",
      "path": "",
      "port": 8000,
      "projectId": "",
      "qualifiedName": "dws@a96be22c-77f3-46ea-96ab-c8913052ec7d",
      "sourceType": "dws",
      "workspaceVsId": {}
    },
    "business_attributes": {
      "businessName": {
        "confidence": 1,
        "confirmed": true,
        "name": "dws0505"
      }
    },
    "create_time": "2023-05-17T06:32:00.511+00:00",
    "display_text": "dws0505",
    "domain_id": 123456,
    "extended_attributes": {},
    "guid": "a14d047e-3d67-4f71-90f0-53b6759a7fa5",
    "instance_id": [
      "123456"
    ],
    "multi_attributes": {
      "tags": [
        {
          "confidence": 1,
          "confirmed": false,
          "name": "tagName"
        }
      ]
    },
    "privilege_info": {
      "inherit_privileges": [],
      "privileges": []
    },
    "project_id": 123456,
    "status": "ACTIVE",
    "super_type_names": [
      "base.Asset",
      "base.Infrastructure"
    ],
    "type_display_name": "test",
    "type_name": "dataasset.Source",
    "update_time": "2023-05-17T06:32:00.511+00:00",
    "updated_by": "username",
    "version": 0,
    "workspace_id": [
      "123456"
    ]
  },
  "referred_entities": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
