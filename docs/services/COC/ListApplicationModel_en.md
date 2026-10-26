# ListApplicationModel

Query the lower-level sub-applications, components, and groups

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/application-model/next`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    optional    string    query    application id
  --component_id
    optional    string    query    component id
  --limit
    optional    integer    query    Maximum number of returned records
  --marker
    optional    string    query    Pagination parameter, which is the last ID of the previous page request
  --page_no
    optional    integer    query    Page number
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListApplicationModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListApplicationModel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "application_id": "value",
    "component_id": "value",
    "limit": 1,
    "marker": "value",
    "page_no": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListApplicationModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.sub_applications.[N].id
    string    -
  data.sub_applications.[N].name
    string    -
  data.sub_applications.[N].code
    string    -
  data.sub_applications.[N].description
    string    -
  data.sub_applications.[N].domain_id
    string    -
  data.sub_applications.[N].parent_id
    string    -
  data.sub_applications.[N].is_collection
    boolean    -
  data.sub_applications.[N].path
    string    -
  data.sub_applications.[N].create_time
    string    -
  data.sub_applications.[N].update_time
    string    -
  data.components.[N].id
    string    -
  data.components.[N].name
    string    -
  data.components.[N].code
    string    -
  data.components.[N].domain_id
    string    -
  data.components.[N].application_id
    string    -
  data.components.[N].path
    string    -
  data.groups.[N].id
    string    -
  data.groups.[N].name
    string    -
  data.groups.[N].code
    string    -
  data.groups.[N].domain_id
    string    -
  data.groups.[N].region_id
    string    -
  data.groups.[N].application_id
    string    -
  data.groups.[N].component_id
    string    -
  data.groups.[N].sync_mode
    string    -
  data.groups.[N].vendor
    string    -
  data.groups.[N].sync_rules
    string    -
  data.groups.[N].relation_configurations.[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
