# CheckClusterShrink

Pre-scale-in check to ensure both pre- and post-scale-in conditions meet normal operation requirements.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/shrink-check`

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
  --check_item
    required    string    query    **Parameter Description**:
    Check item. Currently, only 3 values are available.
    **Constraints**:
    N/A.
    **Value Range**:
    - guc: Check whether the current GUC parameters meet the scale-in conditions.
    - schema: Check whether there are tables affecting scale-in under all schemas.
    - disk: Check whether the disk capacity meets the requirements after scale-in.
    
    **Default Value**:
    N/A.
  --shrink_count
    required    integer    query    **Parameter Description**:
    Number of nodes to be scaled in.
    **Constraints**:
    N/A.
    **Value Range**:
    Minimum value is 3, maximum value is the total number of current nodes minus 3.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS CheckClusterShrink --cli-profile=profileName --project_id=value --cluster_id=value --check_item=value --shrink_count=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_passed
    boolean    **Parameter Description**:
    Whether the check is passed. If not, adjust the scale-in node count and retry, or the current cluster does not meet the scale-in preconditions.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_passed": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
