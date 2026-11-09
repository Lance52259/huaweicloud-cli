# ShowCompletionRate

On-Time Completion Rate of Query Requirements

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v1/{{project_id}}/completion-rate/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --date_range
    optional    string    body    Frequency
  --dividend.custom_field16
    optional    string    body    Custom Parameter
  --dividend.custom_field17
    optional    string    body    Custom Parameter
  --dividend.custom_field18
    optional    string    body    Custom Parameter
  --dividend.custom_field19
    optional    string    body    Custom Parameter
  --dividend.custom_field20
    optional    string    body    Custom Parameter
  --dividend.custom_field21
    optional    string    body    Custom Parameter
  --dividend.custom_field22
    optional    string    body    Custom Parameter
  --dividend.custom_field23
    optional    string    body    Custom Parameter
  --dividend.custom_field24
    optional    string    body    Custom Field
  --dividend.custom_field25
    optional    string    body    Custom Parameter
  --dividend.custom_field26
    optional    string    body    Custom Field
  --dividend.custom_field27
    optional    string    body    Custom Parameter
  --dividend.custom_field28
    optional    string    body    Custom Parameter
  --dividend.custom_field29
    optional    string    body    Custom Parameter
  --dividend.custom_field30
    optional    string    body    Custom Parameter
  --dividend.custom_field31
    optional    string    body    Custom Parameter
  --dividend.custom_field32
    optional    string    body    Custom Parameter
  --dividend.custom_field33
    optional    string    body    Custom Field
  --dividend.custom_field34
    optional    string    body    Custom Parameter
  --dividend.custom_field35
    optional    string    body    Custom Parameter
  --dividend.custom_field36
    optional    string    body    Custom Field
  --dividend.custom_field37
    optional    string    body    Custom Parameter
  --dividend.custom_field38
    optional    string    body    Custom Parameter
  --dividend.custom_field39
    optional    string    body    Custom Field
  --dividend.custom_field40
    optional    string    body    Custom Parameter
  --dividend.on_time
    optional    string    body    On Time or Not
  --divisor
    optional    object    body    Indicator Denominator Filter Criteria
  --metric_type
    optional    string    body    Type
  --sprint_id
    optional    string    body    Iteration ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ShowCompletionRate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ShowCompletionRate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "date_range": "1590940800000,1593446400000",
    "dividend": {
      "custom_field16": "The value range depends on the user-defined type.",
      "custom_field17": "The value range depends on the user-defined type.",
      "custom_field18": "The value range depends on the user-defined type.",
      "custom_field19": "The value range depends on the user-defined type.",
      "custom_field20": "The value range depends on the user-defined type.",
      "custom_field21": "The value range depends on the user-defined type.",
      "custom_field22": "The value range depends on the user-defined type.",
      "custom_field23": "The value range depends on the user-defined type.",
      "custom_field24": "The value range depends on the user-defined type.",
      "custom_field25": "The value range depends on the user-defined type.",
      "custom_field26": "The value range depends on the user-defined type.",
      "custom_field27": "The value range depends on the user-defined type.",
      "custom_field28": "The value range depends on the user-defined type.",
      "custom_field29": "The value range depends on the user-defined type.",
      "custom_field30": "The value range depends on the user-defined type.",
      "custom_field31": "The value range depends on the user-defined type.",
      "custom_field32": "The value range depends on the user-defined type.",
      "custom_field33": "The value range depends on the user-defined type.",
      "custom_field34": "The value range depends on the user-defined type.",
      "custom_field35": "The value range depends on the user-defined type.",
      "custom_field36": "The value range depends on the user-defined type.",
      "custom_field37": "The value range depends on the user-defined type.",
      "custom_field38": "The value range depends on the user-defined type.",
      "custom_field39": "The value range depends on the user-defined type.",
      "custom_field40": "The value range depends on the user-defined type.",
      "on_time": "ontime|all"
    },
    "divisor": {},
    "metric_type": "completion_rate|bug_density|bugs_per_developer",
    "sprint_id": "234567"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ShowCompletionRate --cli-profile=profileName --cli-jsonInput=request.json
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
