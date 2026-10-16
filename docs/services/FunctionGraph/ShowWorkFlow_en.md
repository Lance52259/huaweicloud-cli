# ShowWorkFlow

This API is used to query the metadata of specified function flow instance.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Flow ID.
```

## Examples

```bash
hcloud FunctionGraph ShowWorkFlow --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique flow ID.
  workflow_urn
    string    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  created_time
    string    Flow creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  updated_time
    string    Flow modification time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  created_by
    string    Flow creator.
  lts_group_id
    string    Log group ID for an express flow. This parameter is returned only when the log level is not NONE.
  lts_stream_id
    string    Log stream ID for an express flow. This parameter is returned only when the log level is not NONE.
  definition.name
    string    Flow name.
  definition.description
    string    Flow description.
  definition.start
    string    Start node ID.
  definition.triggers.[N].trigger_name
    string    Trigger name.
  definition.triggers.[N].trigger_type
    string    Trigger type. Options:
    - FLOWTIMER
    - SMN
    - APIG (shared)
    - APIG_DE (dedicated)
    - OBS
  definition.triggers.[N].enabled
    boolean    Whether to enable the trigger.
  definition.triggers.[N].trigger_config.bucket
    string    OBS bucket name. This parameter is mandatory when trigger_type is set to OBS.
  definition.triggers.[N].trigger_config.events.[N]
    array<string>    OBS events. This parameter is mandatory when trigger_type is set to OBS.
  definition.triggers.[N].trigger_config.prefix
    string    Object name prefix, which is mandatory when trigger_type is set to OBS.
  definition.triggers.[N].trigger_config.suffix
    string    Object name suffix, which is mandatory when trigger_type is set to OBS.
  definition.functions.[N].name
    string    Function name, which must be unique in a flow.
  definition.functions.[N].operation
    string    Function URN.
  definition.functions.[N].metadata
    object    Custom function attribute.
  definition.states.[N].action_mode
    string    Action execution mode. Serial and parallel modes are supported. The default mode is serial.
  definition.states.[N].actions.[N].function_ref.ref_name
    string    Function reference name, which must be the same as the name in the outer functions.
  definition.states.[N].actions.[N].function_ref.invoke_mode
    string    Function invocation mode. Currently, only synchronous invocation is supported.
  definition.states.[N].actions.[N].function_ref.arguments
    object    Input parameters for function execution. Constants can be referenced.
    
    Format: parameter path | constant value/path
    
    The parameter path is the JSONPath (for example, $.a.b[0].c) of an input parameter.
    
    The constant value can be a number, string (enclosed in single quotation marks), or Boolean.
    
    The constant path is the JSONPath of a constant. It must be represented with $CONST for a root node. For example, $CONST.a.b.
  definition.states.[N].on_errors.[N].error
    string    Error matching expression, which is used to filter exceptions.
  definition.states.[N].on_errors.[N].transition
    string    ID of the next node.
  definition.states.[N].on_errors.[N].retry_ref
    string    Retry policy name.
  definition.states.[N].id
    string    Node ID, which must be unique in the flow.
  definition.states.[N].name
    string    Node name.
  definition.states.[N].type
    string    Node type.
  definition.states.[N].end
    boolean    Whether the node is an end node.
  definition.states.[N].transition
    string    ID of the next node.
  definition.states.[N].state_data_filter.input
    string    Input filter expression (JSONPath).
  definition.states.[N].state_data_filter.output
    string    Output filter expression (JSONPath).
  definition.states.[N].duration
    integer    Waiting time, in seconds. This parameter is mandatory and valid only when the node type is Sleep.
  definition.constants
    object    Constants.
  definition.retries.[N].name
    string    Retry policy name, which must be unique in a flow.
  definition.retries.[N].delay
    integer    Retry interval, in seconds. Default value: 1.
  definition.retries.[N].max_attempts
    integer    Maximum number of retry attempts. Default value: 3.
  definition.mode
    string    Flow type.- NORMAL: better for common services that take a long time to execute. Flows of this type support persistence and query of historical execution records and asynchronous invocation.- EXPRESS: better for services that take less than five minutes to execute but need premium performance. Flows of this type support both synchronous and asynchronous invocations, but do not support persistence of historical execution records.By default, NORMAL is used.
  definition.express_config.log_level
    string    Execution log level, which is valid only when mode is set to EXPRESS. 
    
    Options: 
    - ALL: Execution logs of all nodes will be recorded. 
    - ERROR: Only execution logs of abnormal nodes will be recorded.
    NONE: No logs will be recorded.
    
    To set this parameter to ALL or ERROR, enable LTS first.
  definition.enterprise_project_id
    string    Enterprise project ID.
  definition.enable_stream_response
    boolean    if enable return stream
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
