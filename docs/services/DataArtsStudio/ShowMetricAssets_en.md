# ShowMetricAssets

This API is used to query metric assets.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/metric-assets/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --query
    required    string    body    Query criteria
  --architecture_guid
    optional    string    body    Metric asset ID
  --include_sub_architecture
    optional    boolean    body    Whether to query submetrics
  --limit
    optional    integer    body    Maximum number of requests at a time
  --offset
    optional    integer    body    Offset
  --search_name_description
    optional    boolean    body    Whether to query metrics by name and description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowMetricAssets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowMetricAssets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "architecture_guid": "string",
    "include_sub_architecture": true,
    "limit": 0,
    "offset": 0,
    "query": "string",
    "search_name_description": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowMetricAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of metric assets
  entities.[N].attributes
    object    Attributes
  entities.[N].connection.guid
    string    Associated GUID
  entities.[N].connection.display_text
    string    Displayed text
  entities.[N].connection.type_name
    string    Type name
  entities.[N].connection.connection_type
    string    Connection type
  entities.[N].connection.qualified_name
    string    Qualified name
  entities.[N].display_text
    string    Displayed text
  entities.[N].guid
    string    Asset GUID
  entities.[N].type_name
    string    Type name
  entities.[N].tags.[N].name
    string    Asset name
  entities.[N].tags.[N].dexcription
    object    Tag description
  entities.[N].tags.[N].display_text
    string    Tag name
  entities.[N].tags.[N].relation_guid
    string    Associated GUID
  entities.[N].tags.[N].tag_guid
    string    GUID associated with the tag
  entities.[N].classification_names.[N]
    array<string>    Classification names
  scroll_id
    string    scroll_id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "entities": [
    {
      "attributes": {
        "create_time": 1661910746000,
        "definition": "Indicator Example",
        "description": null,
        "name": "indicator",
        "owner": "ei_dayu_y00321344_01",
        "path": "/process_name_first/process_name_second",
        "qualified_name": "1014471843710640128.1014471946009714688.1014472726615900160@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "security_level": null
      },
      "classification_names": [],
      "connection": null,
      "display_text": "indicator",
      "guid": "2fd90dc8-f130-47c2-b6a6-141761c4f9f4",
      "tags": [],
      "type_name": "BusinessMetric"
    }
  ],
  "scroll_id": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
