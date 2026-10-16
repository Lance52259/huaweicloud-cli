# CreateOrUpdateEntities

Create or modify assets

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/datamap/entities`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --entity.attributes
    optional    object    body    attributes
  --entity.business_attributes
    optional    object    body    business attributes
  --entity.create_time
    optional    string    body    createTime
  --entity.created_by
    optional    string    body    createdBy
  --entity.display_text
    optional    string    body    display text
  --entity.domain_id
    optional    string    body    domain id
  --entity.extended_attributes
    optional    object    body    extended attributes
  --entity.guid
    optional    string    body    guid
  --entity.instance_id.[N]
    optional    array<string>    body    instance id
  --entity.multi_attributes
    optional    object    body    multi attributes
  --entity.privilege_info.inherit_privileges.[N]
    optional    array<string>    body    inherit privileges
  --entity.privilege_info.privileges.[N]
    optional    array<string>    body    privileges
  --entity.project_id
    optional    string    body    project id
  --entity.relationship_attributes
    optional    object    body    relationship attributes
  --entity.status
    optional    string    body    status
  --entity.super_type_names.[N]
    optional    array<string>    body    super type names
  --entity.type_display_name
    optional    string    body    type display name
  --entity.type_name
    optional    string    body    type name
  --entity.update_time
    optional    string    body    updateTime
  --entity.updated_attributes.[N]
    optional    array<string>    body    updated attributes
  --entity.updated_by
    optional    string    body    updatedBy
  --entity.version
    optional    number    body    version
  --entity.workspace_id.[N]
    optional    array<string>    body    workspace id
  --referred_entities
    optional    object    body    referred_ entities,Map<String, Entity>
```

## Examples

1. Run `hcloud DataArtsStudio CreateOrUpdateEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateOrUpdateEntities --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "entity": {
      "attributes": "value",
      "business_attributes": "value",
      "create_time": "value",
      "created_by": "value",
      "display_text": "value",
      "domain_id": "value",
      "extended_attributes": "value",
      "guid": "value",
      "instance_id": [
        {}
      ],
      "multi_attributes": "value",
      "privilege_info": {
        "inherit_privileges": [
          {}
        ],
        "privileges": [
          {}
        ]
      },
      "project_id": "value",
      "relationship_attributes": "value",
      "status": "value",
      "super_type_names": [
        {}
      ],
      "type_display_name": "value",
      "type_name": "value",
      "update_time": "value",
      "updated_attributes": [
        {}
      ],
      "updated_by": "value",
      "version": 1,
      "workspace_id": [
        {}
      ]
    },
    "referred_entities": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateOrUpdateEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
