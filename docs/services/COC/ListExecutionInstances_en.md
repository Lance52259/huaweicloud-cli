# ListExecutionInstances

Query the batch instance of a work order step, for example, the ECS instance in the script batch operation.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/executions/instances`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --execution_step_id
    optional    string    query    Work order step ID
  --limit
    optional    integer    query    Number of entries displayed per page
  --offset
    optional    integer    query    The query starts from the next piece of data specified by offset.
```

## Examples

```bash
hcloud COC ListExecutionInstances --cli-profile=profileName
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
  data.[N].id
    integer    Batch execution instance ID
  data.[N].execution_instance_id
    string    Work order instance ID
  data.[N].execution_step_id
    string    Work order step ID
  data.[N].start_time
    integer    Instance execution start time
  data.[N].end_time
    integer    Instance execution end time
  data.[N].status
    string    Instance execution status
  data.[N].message
    string    Instance execution information
  data.[N].properties.{*}
    string    Instance information in a batch is recorded in map format,
    If the script is executed in batches, the instance information in the batch is recorded.
    For example, if APIs are invoked in batches cyclically, record the parameters for invoking APIs and the invoking result.
    {
    "agent_id": "c30c90ac18124a4490ce49aac55xxxx",
    "fixed_ip": "192.168.1.228",
    "resource_name": "ecs-test",
    "region_id": "cn-north-7",
    "provider": "ecs",
    "resource_id": "25aaed31-80f1-4976-8b38-78fd8eexxxx",
    "type": "cloudservers"
    }
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "string"
  ],
  "error_code": "string",
  "error_msg": "string",
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
