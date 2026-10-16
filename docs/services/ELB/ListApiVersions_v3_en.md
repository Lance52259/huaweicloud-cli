# ListApiVersions

This API is used to query all available ELB API versions. Generally, APIs of a later version (v3 is the latest version) support more features than those of an earlier version.
Note the following when using APIs of different versions:
- The API (POST /v3/{project_id}/elb/loadbalancers) cannot be used to create shared load balancers. To create a shared load balancer, you can call v2/v2.0 API, the API (/v3/{project_id}/elb/loadbalancers/batch-create) to batch create load balancers, or the API (/v3/{project_id}/elb/loadbalancers/{loadbalancer_id}/clone) to copy a load balancer.
- Other v3 APIs can be used to manage both dedicated and shared load balancers and their associated resources. For example, you can call the API (POST /v3/{project_id}/elb/listeners) to add a listener to a shared load balancer. However, some features of dedicated load balancers are not supported. For details, see each API description.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ELB ListApiVersions/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    **Definition**: Specifies the API version.
    
    **Range**: The value can be **v3**, **v2**, or **v2.0** in descending order.
  versions.[N].status
    string    **Definition**: Specifies the status of the API version.
    
    **Range**:
    - **CURRENT**: current version, which is the latest supported API version.
    - **STABLE**: stable version
    - **DEPRECATED**: discarded version
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
