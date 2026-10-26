# ListApplicationGroups

Query Grouping.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    Maximum number of returns.
  --application_id
    optional    string    query    Application ID.
  --code
    optional    string    query    Group code.
  --component_id
    optional    string    query    Component ID.
  --id_list
    optional    array<string>    query    Group ID Set.
  --marker
    optional    string    query    Pagination parameter, the last ID of the previous page request.
  --name_like
    optional    string    query    Fuzzy matching of group names.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListApplicationGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListApplicationGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "application_id": "value",
    "code": "value",
    "component_id": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name_like": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListApplicationGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    UUID assigned by CloudCMDB.
  data.[N].name
    string    UUID assigned by CloudCMDB.
  data.[N].vendor
    string    Manufacturer (default RMS, can be filled as RMS/ALI/OTHER).
  data.[N].code
    string    code。
  data.[N].domain_id
    string    Domain ID.
  data.[N].region_id
    string    region id。
  data.[N].component_id
    string    component id。
  data.[N].application_id
    string    application id。
  data.[N].ep_id
    string    Enterprise project ID.
  data.[N].sync_mode
    string    Resource association mode. MANUAL indicates manual association, and AUTO indicates intelligent association.
  data.[N].rule_tags
    string    Associated tags.
  data.[N].relation_configurations.[N].type
    string    Configuration type, the application-component-environment corresponding to this configuration group in the APM service, which can be used to obtain performance information related to the APM service during fault diagnosis
  data.[N].relation_configurations.[N].parameters.{*}
    string    Configuration Parameters
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"data\": [\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"vendor\": \"string\",\n      \"code\": \"string\",\n      \"domain_id\": \"string\",\n      \"region_id\": \"string\",\n      \"component_id\": \"string\",\n      \"application_id\": \"string\",\n      \"ep_id\": \"string\",\n      \"sync_mode\": \"string\",\n      \"rule_tags\": \"string\",\n      \"relation_configurations\": [\n        {}\n      ]\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
