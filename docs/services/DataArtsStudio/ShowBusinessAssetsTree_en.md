# ShowBusinessAssetsTree

Query the business asset directory tree level by level, including business objects and logical entities synchronized with data specifications

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/business-assets/tree/subnode`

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
    optional    string    query    guid
```

## Examples

```bash
hcloud DataArtsStudio ShowBusinessAssetsTree --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  business_catalog_guid
    string    business catalog guid
  business_catalog_name
    string    business catalog name
  business_catalog_name_eng
    string    business catalog name eng
  level
    string    level
  qualified_name
    string    qualified name
  ordinal
    integer    ordinal
  logic_entity_nodes.[N].logic_entity_guid
    string    logic entity guid
  logic_entity_nodes.[N].logic_entity_name
    string    logic entity name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "business_catalog_guid": "5ae65812-d0a6-43a7-876a-c43561e92f3b",
  "business_catalog_name": "ZTY",
  "business_catalog_name_eng": "ZTY",
  "child_nodes": [
    {
      "business_catalog_guid": "9b5cab1f-be30-47f9-9138-4427e808daa3",
      "business_catalog_name": "zty_l2",
      "business_catalog_name_eng": "zty_l2",
      "child_nodes": [],
      "level": "L2",
      "logic_entity_nodes": [],
      "ordinal": 1,
      "qualified_name": "ZTY.zty_l2@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-1b59d3c777ad4d619b89eeac4f3cce87"
    }
  ],
  "level": "L1",
  "logic_entity_nodes": [
    {
      "logic_entity_guid": "b8ef87fb-e190-4c10-815e-9b43dae366b2",
      "logic_entity_name": "luojiyi"
    }
  ],
  "ordinal": 470,
  "qualified_name": "ZTY@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-1b59d3c777ad4d619b89eeac4f3cce87"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
