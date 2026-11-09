# UpdateWorkFlow

This API is used to modify the metadata of a specified function flow instance.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/workflows/{{workflow_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Flow ID.
  --constants
    required    object    body    Constants.
  --functions.[N].name
    required    string    body    Function name, which must be unique in a flow.
  --functions.[N].operation
    required    string    body    Function URN.
  --name
    required    string    body    Flow name.
  --retries.[N].name
    required    string    body    Retry policy name, which must be unique in a flow.
  --start
    required    string    body    Start node ID.
  --states.[N].end
    required    boolean    body    Whether the node is an end node.
  --states.[N].id
    required    string    body    Node ID, which must be unique in the flow.
  --states.[N].name
    required    string    body    Node name.
  --states.[N].transition
    required    string    body    ID of the next node.
  --states.[N].type
    required    string    body    Node type.
  --description
    optional    string    body    Flow description.
  --enable_stream_response
    optional    boolean    body    if enable return stream
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --express_config.log_level
    optional    string    body    Execution log level, which is valid only when mode is set to EXPRESS. 
    
    Options: 
    - ALL: Execution logs of all nodes will be recorded. 
    - ERROR: Only execution logs of abnormal nodes will be recorded.
    NONE: No logs will be recorded.
    
    To set this parameter to ALL or ERROR, enable LTS first.
  --functions.[N].metadata
    optional    object    body    Custom function attribute.
  --mode
    optional    string    body    Flow type.- NORMAL: better for common services that take a long time to execute. Flows of this type support persistence and query of historical execution records and asynchronous invocation.- EXPRESS: better for services that take less than five minutes to execute but need premium performance. Flows of this type support both synchronous and asynchronous invocations, but do not support persistence of historical execution records.By default, NORMAL is used.
  --retries.[N].delay
    optional    integer    body    Retry interval, in seconds. Default value: 1.
  --retries.[N].max_attempts
    optional    integer    body    Maximum number of retry attempts. Default value: 3.
  --states.[N].action_mode
    optional    string    body    Action execution mode. Serial and parallel modes are supported. The default mode is serial.
  --states.[N].actions.[N].function_ref.arguments
    optional    object    body    Input parameters for function execution. Constants can be referenced.
    
    Format: parameter path | constant value/path
    
    The parameter path is the JSONPath (for example, $.a.b[0].c) of an input parameter.
    
    The constant value can be a number, string (enclosed in single quotation marks), or Boolean.
    
    The constant path is the JSONPath of a constant. It must be represented with $CONST for a root node. For example, $CONST.a.b.
  --states.[N].actions.[N].function_ref.invoke_mode
    optional    string    body    Function invocation mode. Currently, only synchronous invocation is supported.
  --states.[N].actions.[N].function_ref.ref_name
    optional    string    body    Function reference name, which must be the same as the name in the outer functions.
  --states.[N].duration
    optional    integer    body    Waiting time, in seconds. This parameter is mandatory and valid only when the node type is Sleep.
  --states.[N].on_errors.[N].error
    optional    string    body    Error matching expression, which is used to filter exceptions.
  --states.[N].on_errors.[N].retry_ref
    optional    string    body    Retry policy name.
  --states.[N].on_errors.[N].transition
    optional    string    body    ID of the next node.
  --states.[N].state_data_filter.input
    optional    string    body    Input filter expression (JSONPath).
  --states.[N].state_data_filter.output
    optional    string    body    Output filter expression (JSONPath).
  --triggers.[N].enabled
    optional    boolean    body    Whether to enable the trigger.
  --triggers.[N].trigger_config.bucket
    optional    string    body    OBS bucket name. This parameter is mandatory when trigger_type is set to OBS.
  --triggers.[N].trigger_config.events.[N]
    optional    array<string>    body    OBS events. This parameter is mandatory when trigger_type is set to OBS.
  --triggers.[N].trigger_config.prefix
    optional    string    body    Object name prefix, which is mandatory when trigger_type is set to OBS.
  --triggers.[N].trigger_config.suffix
    optional    string    body    Object name suffix, which is mandatory when trigger_type is set to OBS.
  --triggers.[N].trigger_name
    optional    string    body    Trigger name.
  --triggers.[N].trigger_type
    optional    string    body    Trigger type. Options:
    - FLOWTIMER
    - SMN
    - APIG (shared)
    - APIG_DE (dedicated)
    - OBS
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph UpdateWorkFlow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateWorkFlow --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "constants": {
      "input": {
        "bucket": "default_bucket"
      }
    },
    "description": "test-flow-description",
    "enable_stream_response": false,
    "enterprise_project_id": "test-project-id",
    "express_config": {
      "log_level": "NONE"
    },
    "functions": [
      {
        "metadata": {
          "action_template_category": "video",
          "action_template_name": "templateA",
          "action_template_provider_name": "obs"
        },
        "name": "functionName",
        "operation": "urn:fss:cn-north-7:*:test_workflow"
      }
    ],
    "mode": "NORMAL",
    "name": "test-flow",
    "retries": [
      {
        "delay": 10,
        "max_attempts": 5,
        "name": "retry-policy1"
      }
    ],
    "start": "Start",
    "states": [
      {
        "action_mode": "sequential",
        "actions": [
          {
            "function_ref": {
              "arguments": {
                "account": "$.account",
                "dynamic_source": {
                  "bucket": "$.input.bucket | $.constants.input.bucket"
                }
              },
              "invoke_mode": "synchronize",
              "ref_name": "functionName"
            }
          }
        ],
        "duration": 5,
        "end": false,
        "id": "Start",
        "name": "function1",
        "on_errors": [
          {
            "error": "$.errorCode == 500",
            "retry_ref": "retry-policy1",
            "transition": "Node1"
          }
        ],
        "state_data_filter": {
          "input": "$.body",
          "output": "$.body"
        },
        "transition": "Node1",
        "type": "Operation"
      }
    ],
    "triggers": [
      {
        "enabled": false,
        "trigger_config": {
          "bucket": "bucket",
          "events": [
            {}
          ],
          "prefix": "pre",
          "suffix": "mp4"
        },
        "trigger_name": "trigger-obs",
        "trigger_type": "OBS"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph UpdateWorkFlow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enable_stream_response
    boolean    Whether the function stream returns streaming data
  id
    string    Unique flow ID.
  workflow_urn
    string    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  name
    string    Flow name.
  description
    string    Flow description.
  created_time
    string    Flow creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  updated_time
    string    Flow modification time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  created_by
    string    Flow creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
