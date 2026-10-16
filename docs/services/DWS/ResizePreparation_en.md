# ResizePreparation

Configure the scale-out configuration file to complete preparation for scaling.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/resize-with-existed-nodes/preparation`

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
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --is_retry
    required    boolean    body    **Parameter Description**:
    Whether this is a scale-out preparation retry.
    **Constraints**:
    N/A.
    **Value Range**:
    true: Scale-out preparation retry;
    false: First scale-out preparation;
    **Default Value**:
    false
  --num_node
    required    integer    body    **Parameter Description**:
    Number of scale-out nodes.
    **Value Range:**
    Greater than or equal to 3.
```

## Examples

```bash
hcloud DWS ResizePreparation --cli-profile=profileName --project_id=value --cluster_id=value --is_retry=true --num_node=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Parameter Description**:
    Job ID of scale-out preparation.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9080f9995fc020019960f54541002c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
