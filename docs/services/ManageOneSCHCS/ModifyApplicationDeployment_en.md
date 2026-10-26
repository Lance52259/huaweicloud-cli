# ModifyApplicationDeployment

Modify an application deployment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --id
    required    string    path    Indicates the ID of the application deployment.
  --graph_content
    required    string    body    Indicates deployment parameters.
  --name
    required    string    body    Indicates the name of an application deployment. The value can contain 1 to 128 characters and cannot start or end with a space. Only letters, digits, hyphens (-), underscores (_), dots (.), and spaces are allowed.
  --description
    optional    string    body    Indicates the description, which can contain 0 to 256 characters. Angle brackets (<>) are not allowed.
  --execute_time
    optional    string    body    Execution time, separate multiple times with commas, such as "10:00,11:00".
  --input_params.[N].is_sensitive
    optional    integer    body    Whether sensitive parameters,0-false,1-true.
  --input_params.[N].key
    optional    string    body    Indicates the parameter name.
  --input_params.[N].value
    optional    string    body    Indicates the parameter value.
  --mode
    optional    string    body    Indicates the mode of execution.
  --output_params.[N].is_sensitive
    optional    integer    body    Whether sensitive parameters,0-false,1-true.
  --output_params.[N].key
    optional    string    body    Indicates the parameter name.
  --output_params.[N].value
    optional    string    body    Indicates the parameter value.
  --specified_end_at
    optional    string    body    Scheduled execution stop time, format year-month-day, such as "2020-07-31".
  --specified_start_at
    optional    string    body    Scheduled execution start time, format year-month-day, such as "2020-07-20".
  --time_zone
    optional    string    body    Indicates the time zone of the user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyApplicationDeployment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyApplicationDeployment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "execute_time": "value",
    "graph_content": "value",
    "input_params": [
      {
        "is_sensitive": 1,
        "key": "value",
        "value": "value"
      }
    ],
    "mode": "value",
    "name": "value",
    "output_params": [
      {
        "is_sensitive": 1,
        "key": "value",
        "value": "value"
      }
    ],
    "specified_end_at": "value",
    "specified_start_at": "value",
    "time_zone": "value"
  },
  "path": {
    "application_id": "value",
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
