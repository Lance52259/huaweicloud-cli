# ShowLineage

query Lineage

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/entities/{{guid}}/lineage`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --guid
    required    string    path    guid
  --depth
    optional    integer    query    Lineage link length, default value 5
  --direction
    optional    string    query    Query direction, value range: BOTH, IN, OUT. default value:BOTH
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowLineage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowLineage --skeleton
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
    "depth": 1,
    "direction": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  base_entity_guid
    string    guid
  guid_entity_map
    object    entity map:Map(String, OpenEntityHeader)
  relations.[N].from_entity_id
    string    from entity id
  relations.[N].relationship_id
    string    relationship id
  relations.[N].to_entity_id
    string    to entity id
  referred_entities
    object    referred entities:Map(String, OpenEntity)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "base_entity_guid": "c1cba918-24d3-4dc4-a65c-178e57b14458",
  "guid_entity_map": {
    "223d0579-cf6f-4439-950b-7372a0f1a5a2": {
      "attributes": {
        "create_time": 0,
        "description": "This temp entity was generated from DLF lineage service",
        "name": "flink_02",
        "owner": "userName",
        "qualified_name": "MRS_Flink_Job_001.flink_02@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
        "security_level": null
      },
      "classification_names": [],
      "connection": null,
      "display_text": "flink_02",
      "guid": "223d0579-cf6f-4439-950b-7372a0f1a5a2",
      "tags": [],
      "type_name": "flink_table"
    },
    "c1cba918-24d3-4dc4-a65c-178e57b14458": {
      "attributes": {
        "create_time": 0,
        "description": "This temp entity was generated from DLF lineage service",
        "name": "flink_01",
        "owner": "userName",
        "qualified_name": "MRS_Flink_Job_001.flink_01@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
        "security_level": null
      },
      "classification_names": [],
      "connection": null,
      "display_text": "flink_01",
      "guid": "c1cba918-24d3-4dc4-a65c-178e57b14458",
      "tags": [],
      "type_name": "flink_table"
    },
    "e2f63e6a-206d-4090-a032-7e038d507269": {
      "attributes": {
        "create_time": null,
        "description": "Workspace: kw_test",
        "inputs": [
          {
            "guid": "223d0579-cf6f-4439-950b-7372a0f1a5a2",
            "name": "flink_02",
            "typeName": "flink_table",
            "uniqueAttributes": {
              "qualifiedName": "MRS_Flink_Job_001.flink_02@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace              -b88c445407b24283aa949f9833a38fd8"
            }
          }
        ],
        "name": "MRS_Flink_Job_001",
        "outputs": [
          {
            "guid": "c1cba918-24d3-4dc4-a65c-178e57b14458",
            "name": "flink_01",
            "typeName": "flink_table",
            "uniqueAttributes": {
              "qualifiedName": "MRS_Flink_Job_001.flink_01@FLINK.f9a70740-6a5e-492a-a369-9779fd952f85.0833a5737480d53b2f25c010dc1a7b88-workspace              -b88c445407b24283aa949f9833a38fd8"
            }
          }
        ],
        "owner": "userName",
        "qualified_name": "509207.42419233-b3f5-42b3-a314-336132c23328@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace              -1b59d3c777ad4d619b89eeac4f3cce87",
        "security_level": "l1"
      },
      "classification_names": [],
      "connection": null,
      "display_text": "MRS_Flink_Job_001",
      "guid": "e2f63e6a-206d-4090-a032-7e038d507269",
      "tags": [],
      "type_name": "flink_node"
    }
  },
  "referred_entities": {},
  "relations": [
    {
      "from_entity_id": "e2f63e6a-206d-4090-a032-7e038d507269",
      "relationship_id": "b5ec94b0-e779-49a8-adef-f6bbf46bf63c",
      "to_entity_id": "c1cba918-24d3-4dc4-a65c-178e57b14458"
    },
    {
      "from_entity_id": "223d0579-cf6f-4439-950b-7372a0f1a5a2",
      "relationship_id": "7a1b8777-3bd9-460a-b729-70d3d3bf3744",
      "to_entity_id": "e2f63e6a-206d-4090-a032-7e038d507269"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
