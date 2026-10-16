# RestoreLoadbalancer

This API is used to restore a load balancer from the recycle bin.

- Service: ELB (ELB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/elb/recycle-bin/loadbalancers/{{loadbalancer_id}}/recover`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB RestoreLoadbalancer/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  type
    string    **Definition**: Specifies the load balancer type.
    
    **Range**:
    - **v2**: shared load balancers
    - **v3**: dedicated load balancers
  job_id
    string    **Definition**: Specifies the restoration task ID.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "062804a2-9e39-4dde-bd9b-271859ee312b",
  "request_id": "841e0da7-5835-4130-9a47-01688f34a154",
  "type": "v3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
