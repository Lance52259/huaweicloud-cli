# CreateOrUpdateAsset

This API is used to create or update asset

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --entity.attributes
    required    object    body    attributes of asset, structure: Map<String, Object>
  --entity.type_name
    required    string    body    type name
  --entity.classifications.[N].attributes
    optional    object    body    attributes of classification, structure: Map<String, Object>
  --entity.classifications.[N].entity_guid
    optional    string    body    guid
  --entity.classifications.[N].propagate
    optional    boolean    body    is propagate
  --entity.classifications.[N].type_name
    optional    string    body    type name
  --entity.classifications.[N].validity_periods.[N].end_time
    optional    string    body    end time
  --entity.classifications.[N].validity_periods.[N].start_time
    optional    string    body    start time
  --entity.classifications.[N].validity_periods.[N].time_zone
    optional    string    body    time zone
  --entity.create_time
    optional    number    body    create time
  --entity.create_user
    optional    string    body    create suer
  --entity.display_text
    optional    string    body    display info
  --entity.guid
    optional    string    body    guid
  --entity.meanings.[N].confidence
    optional    integer    body    confidence id
  --entity.meanings.[N].create_user
    optional    string    body    create user
  --entity.meanings.[N].display_text
    optional    string    body    display info
  --entity.meanings.[N].expression
    optional    string    body    expression
  --entity.meanings.[N].relation_guid
    optional    string    body    relation guid
  --entity.meanings.[N].source
    optional    string    body    source
  --entity.meanings.[N].status
    optional    string    body    status, enum:DISCOVERED,PROPOSED,IMPORTED,VALIDATED,DEPRECATED,OBSOLETE,OTHER
  --entity.meanings.[N].steward
    optional    string    body    steward
  --entity.meanings.[N].term_guid
    optional    string    body    term guid
  --entity.relation_ship_attributes
    optional    object    body    referred ships info, structure: Map<String, Object>
  --entity.status
    optional    string    body    asset status. enum:ACTIVE,DELETED
  --entity.update_time
    optional    number    body    update time
  --entity.update_user
    optional    string    body    update user
  --entity.version
    optional    integer    body    version
  --referred_entities
    optional    object    body    referred asset info, structure:map Map<String, AtlasAssetEntity>
```

## Examples

1. Run `hcloud DataArtsStudio CreateOrUpdateAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateOrUpdateAsset --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "entity": {
      "attributes": "value",
      "classifications": [
        {
          "attributes": "value",
          "entity_guid": "value",
          "propagate": true,
          "type_name": "value",
          "validity_periods": [
            {
              "end_time": "value",
              "start_time": "value",
              "time_zone": "value"
            }
          ]
        }
      ],
      "create_time": 1,
      "create_user": "value",
      "display_text": "value",
      "guid": "value",
      "meanings": [
        {
          "confidence": 1,
          "create_user": "value",
          "display_text": "value",
          "expression": "value",
          "relation_guid": "value",
          "source": "value",
          "status": "value",
          "steward": "value",
          "term_guid": "value"
        }
      ],
      "relation_ship_attributes": "value",
      "status": "value",
      "type_name": "value",
      "update_time": 1,
      "update_user": "value",
      "version": 1
    },
    "referred_entities": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateOrUpdateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
