# ParseUserBehavior

User Behavior Analysis

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/datamap/uba`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --event
    required    string    body    -
  --params.[N].filter.attribute
    optional    string    body    Filter attribute dimensions,values:typeName,base.DataAsset.sourceType,classifications.name,tags.name,securityLevel.name,workspaceId
  --params.[N].filter.condition
    optional    string    body    condition,values AND,OR
  --params.[N].filter.operator
    optional    string    body    operator, values:EQ,IN
  --params.[N].filter.value.[N]
    optional    array<string>    body    Attribute filter value changes according to attribute. If attribute is data source: base.DataAsset.sourceType, the value can be dws、hive]
  --params.[N].guid
    optional    string    body    -
  --params.[N].guid_list.[N]
    optional    array<string>    body    -
  --params.[N].metadata_type_name
    optional    string    body    -
  --params.[N].model_id
    optional    string    body    -
  --params.[N].property_name
    optional    string    body    -
  --params.[N].property_value
    optional    string    body    -
  --params.[N].query
    optional    string    body    query
  --params.[N].source_trace_id
    optional    string    body    -
  --params.[N].super_type_names
    optional    string    body    -
  --params.[N].trace_id
    optional    string    body    -
  --params.[N].type_name
    optional    string    body    type name
  --params.[N].workspace_ids.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ParseUserBehavior --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ParseUserBehavior --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event": "value",
    "params": [
      {
        "filter": {
          "attribute": "value",
          "condition": "value",
          "operator": "value",
          "value": [
            {}
          ]
        },
        "guid": "value",
        "guid_list": [
          {}
        ],
        "metadata_type_name": "value",
        "model_id": "value",
        "property_name": "value",
        "property_value": "value",
        "query": "value",
        "source_trace_id": "value",
        "super_type_names": "value",
        "trace_id": "value",
        "type_name": "value",
        "workspace_ids": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ParseUserBehavior --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
