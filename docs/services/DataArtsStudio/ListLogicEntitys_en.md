# ListLogicEntitys

get logic entities

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/datamap/logicentitys/guid/{{guid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance Id
  --guid
    required    string    path    guid
```

## Examples

```bash
hcloud DataArtsStudio ListLogicEntitys --cli-profile=profileName --project_id=value --instance=value --guid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].version
    number    version
  [N].relationship_attributes
    object    relationship attributes
  [N].super_type_names.[N]
    array<string>    super type names
  [N].business_attributes
    object    business attributes
  [N].multi_attributes
    object    multi attributes
  [N].privilege_info.privileges.[N]
    array<string>    privileges
  [N].privilege_info.inherit_privileges.[N]
    array<string>    inherit privileges
  [N].extended_attributes
    object    extended attributes
  [N].guid
    string    guid
  [N].type_name
    string    type name
  [N].type_display_name
    string    type display name
  [N].display_text
    string    display text
  [N].attributes
    object    attributes
  [N].updated_attributes.[N]
    array<string>    updated attributes
  [N].project_id
    string    project id
  [N].domain_id
    string    domain id
  [N].instance_id.[N]
    array<string>    instance id
  [N].workspace_id.[N]
    array<string>    workspace id
  [N].status
    string    status
  [N].created_by
    string    createdBy
  [N].updated_by
    string    updatedBy
  [N].create_time
    string    createTime
  [N].update_time
    string    updateTime
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "attributes": {
      "alias": "",
      "approvalOwner": "",
      "baseType": "LogicEntity",
      "businessOwner": "",
      "catalogId": "catalog@cn-north-7",
      "code": "test12",
      "createBy": "",
      "createTime": "2025-02-26T09:15:46.094+00:00",
      "description": null,
      "id": "",
      "isHidden": false,
      "name": "test12",
      "nameEng": "",
      "owner": "",
      "path": "171abda634d44255961998b067bd2c40/slf_test1",
      "publishStatus": "",
      "qualifiedName": "slf_test1.test12@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "selfDefinedFields": "",
      "updateBy": "",
      "updateTime": "2025-02-26T09:15:46.094+00:00"
    },
    "business_attributes": {
      "businessName": {
        "confidence": 1,
        "confirmed": true,
        "name": "test12"
      },
      "category": {
        "confidence": 1,
        "confirmed": true,
        "path": "171abda634d44255961998b067bd2c40/slf_test1"
      }
    },
    "create_time": "2025-02-26T09:15:46.463+00:00",
    "created_by": "username",
    "display_text": "test12",
    "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
    "extended_attributes": {},
    "guid": "3ec2aee915ba8f9c2cad41344333f398",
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
      "base.Asset",
      "base.GovernanceAsset"
    ],
    "type_display_name": "LogicEntity",
    "type_name": "datamgt.LogicEntity",
    "update_time": "2025-03-10T01:57:43.234+00:00",
    "updated_by": "username",
    "version": 1,
    "workspace_id": [
      "171abda634d44255961998b067bd2c40"
    ]
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
