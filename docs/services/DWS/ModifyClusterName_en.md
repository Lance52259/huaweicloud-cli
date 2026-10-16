# ModifyClusterName

Modify cluster name.
**Constraints**:
Supported only by guestAgent plugin version 8.3.1 and later.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/clusters/{{cluster_id}}/cluster-name`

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
  --cluster_name
    optional    string    body    **Parameter Description**:
    Modify cluster name request.
    **Constraints**:
    Supported only by guestAgent plugin version 8.3.1 and later.
    **Value Range**:
    Must start with a Chinese or English letter, 3 to 64 characters in length.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS ModifyClusterName --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  job_id
    string    Task ID, which can be used to query task progress information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "g6aa82ba1fc9748389b613e8da13e2fe9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
