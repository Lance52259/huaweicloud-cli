# ShowReleaseHistory

This API is used to obtain historical records of a release.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /cce/cam/v3/clusters/{{cluster_id}}/namespace/{{namespace}}/releases/{{name}}/history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCE ShowReleaseHistory/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].chart_name
    string    **Definition**
    Chart name
    **Constraints**
    A maximum of 64 characters are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  [N].chart_public
    boolean    **Definition**
    Whether the chart is public
    **Constraints**
    N/A
    **Range**
    - **true**: The chart is public.
    - **false** : The chart is not public.
    
    **Default Value**
    false
  [N].chart_version
    string    **Definition**
    Chart version
    **Constraints**
    A maximum of 64 characters are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  [N].cluster_id
    string    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].cluster_name
    string    **Definition**
    Cluster name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].create_at
    string    **Definition**
    Creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].description
    string    **Definition**
    Release description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].name
    string    **Definition**
    Release name
    **Constraints**
    The value must start with a lowercase letter and end with a lowercase letter or digit. Only lowercase letters, digits, and hyphens (-) are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  [N].namespace
    string    **Definition**
    Namespace to which a chart release belongs
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].parameters
    string    **Definition**
    Release parameters
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].resources
    string    **Definition**
    Resources required by a release
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].status
    string    **Definition**
    Release status
    **Constraints**
    N/A
    **Range**
    - **DEPLOYED**: The release has been deployed and is normal.
    - **DELETED**: The release has been deleted.
    - **FAILED**: The release failed to be deployed.
    - **DELETING**: The release is being deleted.
    - **PENDING_INSTALL**: The release is waiting to be installed.
    - **PENDING_UPGRADE**: The release is waiting to be upgraded.
    - **PENDING_ROLLBACK**: The release is waiting to be rolled back.
    - **UNKNOWN**: The release status is unknown, indicating that the release is abnormal. You can manually delete the release and reinstall it.
    
    **Default Value**
    N/A
  [N].status_description
    string    **Definition**
    Release status description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].update_at
    string    **Definition**
    Update time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].values
    string    **Definition**
    Release value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].version
    integer    **Definition**
    Release version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "string"
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
