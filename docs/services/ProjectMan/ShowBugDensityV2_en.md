# ShowBugDensityV2

Query Defect Density

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v2/{{project_id}}/bug-density/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --date_range
    optional    string    body    Frequency
  --dividend.custom_fields.[N].name
    optional    string    body    Indicates the customized field name.
  --dividend.custom_fields.[N].options
    optional    string    body    Values of customized fields, which are separated by commas (,).
  --divisor
    optional    object    body    Indicator Denominator Filter Criteria
  --metric_type
    optional    string    body    Metric Type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ShowBugDensityV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ShowBugDensityV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "date_range": "1590940800000,1593446400000",
    "dividend": {
      "custom_fields": [
        {
          "name": "Issue Type",
          "options": "Online issues and test issues"
        }
      ]
    },
    "divisor": {},
    "metric_type": "bug_density"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ShowBugDensityV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dividend_value
    string    Numerator Value
  divisor_value
    string    Denominator
  metric_name
    string    Name
  metric_value
    string    Indicator Value
  project_id
    string    Project ID
  project_name
    string    Project
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dividend_value": 15,
  "divisor_value": 20,
  "metric_name": "completion_rate|bug_density|bugs_per_developer",
  "metric_value": 0.8945,
  "project_id": "eace9c0a00574de6878ab580daa9a317",
  "project_name": "My Project"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
