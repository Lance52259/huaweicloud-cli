# UpdateEip

Modify the inbound and outbound bandwidth and enabling status.

- Service: CAE (CAE)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cae/eips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    optional    string    body    API version. Fixed value: v1.
  --kind
    optional    string    body    API type. Fixed value: eip.
  --spec.egress.bandwidth_size
    optional    integer    body    Outbound bandwidth.
  --spec.egress.enabled
    optional    boolean    body    Whether to disable the outbound IP address.
  --spec.ingress.bandwidth_size
    optional    integer    body    Inbound bandwidth.
  --spec.ingress.enabled
    optional    boolean    body    Whether to disable the inbound IP address.
```

## Examples

1. Run `hcloud CAE UpdateEip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE UpdateEip --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "spec": {
      "egress": {
        "bandwidth_size": 1,
        "enabled": true
      },
      "ingress": {
        "bandwidth_size": 1,
        "enabled": true
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE UpdateEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
