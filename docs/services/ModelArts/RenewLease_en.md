# RenewLease

This API is used to prolong the running time of a running notebook instance. This API applies to the following scenarios: When you need to prolong the running time of a notebook instance to complete long-time tasks, you can call this API to do so. Before using this API, ensure that you have logged in to the system and have the permission to perform operations on the target notebook instance. In addition, the notebook instance must be running. After this API is called, the system prolongs the running time of the specified notebook instance, so that you can continue to use it. If you do not have the permission to perform operations on the specified notebook instance or the notebook instance is not running, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/notebooks/{{id}}/lease`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --duration
    optional    integer    query    **Definition**: Renewal duration (unit: ms). It is recommended that this parameter be set in **leaseReq**. If the query parameters include **duration**, the value set in **leaseReq** is ignored and the instance is stopped as scheduled. 
    **Constraints**: N/A
    **Range**: 3600000 to 259200000
    **Default Value**: **3600000**
  --duration
    optional    integer    body    **Definition**: The instance stops as scheduled. Its runtime is measured in milliseconds starting now.
    **Constraints**: N/A
    **Range**: 3600000 to 259200000
    **Default Value**: **3600000**
  --type
    optional    string    body    **Definition**: Auto stop type.
    **Constraints**: N/A
    **Range**:
    - **TIMING**: auto stop
    - **IDLE**: stop when idle
    
    **Default Value**: **TIMING**
```

## Examples

1. Run `hcloud ModelArts RenewLease --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts RenewLease --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "duration": 1,
    "type": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "duration": 1
  }
}
```

```bash
hcloud ModelArts RenewLease --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  duration
    integer    **Definition**: Instance runtime, which is calculated based on the instance creation time. If the instance creation time plus the runtime is greater than the current time, the system automatically stops the instance.
    **Range**: N/A
  enable
    boolean    **Definition**: Specifies whether to enable auto stop.
    **Range**: Boolean
    - **true**: Auto stop is enabled.
    - **false**: Auto stop is disabled.
  type
    string    **Definition**: Auto stop type.
    **Range**:
    - **TIMING**: auto stop
    - **IDLE**: stop when idle
  update_at
    integer    **Definition**: Time (UTC) when the instance is last updated (excluding liveness check), accurate to millisecond.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1638841744515,
  "duration": 3600000,
  "enable": true,
  "type": "TIMING",
  "update_at": 1638843018759
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
