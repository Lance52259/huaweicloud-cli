# GetExecution

Querying Work Order Details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/executions/{{execution_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --execution_id
    required    string    path    -
```

## Examples

```bash
hcloud COC GetExecution --cli-profile=profileName --execution_id=value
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
  data.id
    string    id
  data.execution_id
    string    Unique ID of a work order
  data.document_name
    string    Job Name
  data.document_id
    string    Job ID
  data.document_version_id
    string    Job version ID
  data.document_version
    string    Job Version Number
  data.start_time
    integer    Work order execution start time
  data.end_time
    integer    Work order execution end time
  data.update_time
    integer    Work Order Update Time
  data.creator
    string    Work Order Creator
  data.status
    string    Work Order Status
  data.description
    string    Work Order Execution Description
  data.parameters.[N].key
    string    Parameter Name
  data.parameters.[N].value
    string    Parameter Value
  data.tags.[N].key
    string    Key of the work order tag
  data.tags.[N].value
    string    Indicates the value of a work order tag
  data.target_parameter_name
    string    Specifies the name of a specified parameter in the rate mode
  data.targets.[N].key
    string    Execution type of the rate mode. The value is InstanceValues
  data.targets.[N].values.[N]
    array<object>    Execution element in rate mode. Currently, only cmdb resources are supported
  data.type
    string    Work order type:BATCH、RATE_CONTROL、NORMAL
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
