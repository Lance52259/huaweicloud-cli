# ShowDomainReleaseRepoStorage

Tenant storage capacity (Release Repos)

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/storage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsArtifact ShowDomainReleaseRepoStorage --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.used_capacity
    string    **Definition**
    Used storage space (with a unit).
    **Range**
    N/A.
  result.total_capacity
    string    **Definition**
    Maximum storage space of a tenant (with a unit).
    **Range**
    N/A.
  result.used_capacity_size
    integer    **Definition**
    Used storage space (in bytes).
    **Range**
    N/A.
  result.total_capacity_size
    integer    **Definition**
    Maximum storage space of a tenant (in bytes).
    **Range**
    N/A.
  result.package_type
    string    **Definition**
    Yearly/Monthly package type (**0**: no package; **1**: basic; **2**: professional; **3**: platinum).
    **Range**
    N/A.
  result.total_count
    integer    **Definition**
    Repositories in a project.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "package_type": "string",
    "total_capacity": "string",
    "total_capacity_size": 0,
    "total_count": 0,
    "used_capacity": "string",
    "used_capacity_size": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
