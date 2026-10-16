# ListExecutionSteps

Querying Work Order Step Details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/executions/{{execution_id}}/steps`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --execution_id
    required    string    path    -
  --execution_step_id_list
    optional    array<string>    query    Step ID array
  --limit
    optional    integer    query    Number of entries displayed per page
  --offset
    optional    integer    query    The query starts from the next piece of data specified by offset.
```

## Examples

1. Run `hcloud COC ListExecutionSteps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListExecutionSteps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "execution_id": "value"
  },
  "query": {
    "execution_step_id_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud COC ListExecutionSteps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
  data.[N].execution_step_id
    string    Work order step ID
  data.[N].action
    string    Atomic capability action
  data.[N].start_time
    integer    Work Order Step Start Time
  data.[N].end_time
    integer    Work order step end time
  data.[N].message
    string    Work order step execution information
  data.[N].name
    string    Work Order Step Name
  data.[N].status
    string    Work order step execution status
  data.[N].inputs.[N].key
    string    Specifies the key of a parameter
  data.[N].inputs.[N].value
    string    Parameter value
  data.[N].outputs.[N].key
    string    Specifies the key of a parameter
  data.[N].outputs.[N].value
    string    Parameter value
  data.[N].properties.{*}
    string    Additional attribute of a work order step. The value is stored in map format. For example, if the internal IP address is displayed, the value is {"fixed_ip": "192.168.1.228"}
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "action": "string",
      "end_time": 0,
      "execution_step_id": "string",
      "inputs": [
        "string"
      ],
      "message": "string",
      "name": "string",
      "outputs": [
        "string"
      ],
      "properties": {
        "{*}": "string"
      },
      "start_time": 0,
      "status": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
