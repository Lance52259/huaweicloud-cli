# UpdateRedistributionConfigurations

Update redistribution configuration.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution/configurations`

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
  --parallel_jobs
    required    integer    body    **Parameter Description**:
    Concurrency. Default concurrency is 4.
    **Constraints**:
    N/A.
    **Value Range**:
    1~200
    **Default Value**:
    N/A.
  --priority_policy
    required    string    body    **Parameter Description**:
    Redistribution priority policy.
    **Constraints**:
    N/A.
    **Value Range**:
    - default: Default policy
    - small: Small table first
    - large: Large table first
    
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS UpdateRedistributionConfigurations --cli-profile=profileName --project_id=value --cluster_id=value --parallel_jobs=1 --priority_policy=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
