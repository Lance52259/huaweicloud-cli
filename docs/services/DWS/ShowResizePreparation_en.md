# ShowResizePreparation

Obtain scale-out preparation information.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/resize-with-existed-nodes/preparation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    Must be a valid DWS cluster ID.
    **Value Range**:
    36-digit UUID.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS ShowResizePreparation --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Parameter Description**:
    Status of scale-out preparation.
    **Value Range**:
    INIT: Scale-out preparation initializing;
    PREPARING: Scale-out preparation in progress;
    FAIL: Scale-out preparation failed;
    SUCCESS: Scale-out preparation successful;
    WAIT_RETRY: Waiting for scale-out preparation retry;
  is_support
    boolean    **Parameter Description**:
    Whether scale-out preparation is supported.
    **Value Range**:
    true: Scale-out preparation supported;
    false: Scale-out preparation not supported;
  progress
    string    **Parameter Description**:
    Scale-out preparation progress.
    **Value Range**:
    N/A
  instance_ids.[N]
    array<string>    **Parameter Description**:
    Node ID of scale-out preparation;
    **Value Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_ids": [
    "100073a65-9299-47e6-92a3-2af30085f3b8",
    "002ed719-14c6-47b2-875e-37cf422d6b9f",
    "005111f4-0e8e-4b0c-82de-6250a7022d2c"
  ],
  "is_support": true,
  "progress": "75%",
  "status": "PREPARING"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
