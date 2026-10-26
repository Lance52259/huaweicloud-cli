# UpdateTuningParams

This API is used to change the values of tuning parameters.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/job/{{job_id}}/tuning-params/modify-params`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID of a tenant in a region. If the task is a primary/standby task, the parent task ID is used.
  --full_sync.{*}
    optional    string    body    Names and values of full migration parameters.
  --incre_apply.{*}
    optional    string    body    Names and values of incremental replay parameters.
  --incre_capture.{*}
    optional    string    body    Names and values of incremental capture parameters.
  --incre_relay.{*}
    optional    string    body    Names and values of incremental log extraction parameters.
    -**slotAdvanceInterval**: processing interval of logical replication slots in the source database.
  --recovery
    optional    boolean    body    Initialization parameter. The value must be set to **true** for the first invoking. In other cases, this parameter is not specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateTuningParams/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateTuningParams/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "full_sync": {
      "{*}": "value"
    },
    "incre_apply": {
      "{*}": "value"
    },
    "incre_capture": {
      "{*}": "value"
    },
    "incre_relay": {
      "{*}": "value"
    },
    "recovery": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateTuningParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  full_sync.[N].param_name
    string    Parameter name.
  full_sync.[N].param_value
    string    Parameter value.
  full_sync.[N].availability
    string    Whether it is available.
  full_sync.[N].range
    string    Value range.
  incre_capture.[N].param_name
    string    Parameter name.
  incre_capture.[N].param_value
    string    Parameter value.
  incre_capture.[N].availability
    string    Whether it is available.
  incre_capture.[N].range
    string    Value range.
  incre_apply.[N].param_name
    string    Parameter name.
  incre_apply.[N].param_value
    string    Parameter value.
  incre_apply.[N].availability
    string    Whether it is available.
  incre_apply.[N].range
    string    Value range.
  incre_relay.[N].param_name
    string    Parameter name.
  incre_relay.[N].param_value
    string    Parameter value.
  incre_relay.[N].availability
    string    Whether it is available.
  incre_relay.[N].range
    string    Value range.
  modify_result
    string    Indicates whether a parameter is successfully modified. This field is not returned when you query the parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_sync": [],
  "incre_apply": [],
  "incre_capture": [],
  "incre_relay": [
    {
      "param_name": "slotAdvanceInterval",
      "param_value": "5"
    }
  ],
  "modify_result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
