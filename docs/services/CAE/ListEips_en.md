# ListEips

Obtain the EIP list of cluster nodes.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/eips`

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
```

## Examples

```bash
hcloud CAE ListEips --cli-profile=profileName --project_id=value --X-Environment-ID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: eip.
  spec.egress.bandwidth_size
    integer    Outbound bandwidth.
  spec.egress.enabled
    boolean    Whether to disable the outbound IP address.
  spec.egress.ip_list.[N]
    array<string>    Outbound IP address.
  spec.ingress.bandwidth_size
    integer    Inbound bandwidth.
  spec.ingress.enabled
    boolean    Whether to disable the inbound IP address.
  spec.ingress.ip_list.[N]
    array<string>    Inbound IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"eip\",\n  \"spec\": {\n    \"egress\": {\n      \"bandwidth_size\": 20,\n      \"enabled\": true,\n      \"ip_list\": [\n        \"192.168.1.1\",\n        \"192.168.1.2\"\n      ]\n    },\n    \"ingress\": {\n      \"bandwidth_size\": 20,\n      \"enabled\": true,\n      \"ip_list\": [\n        \"192.168.1.3\"\n      ]\n    }\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
