# UpdateInstanceCrossVpcIp

This API is used to modify the private IP address for cross-VPC access.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/crossvpc/modify`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --advertised_ip_contents.{*}
    required    string    body    User-defined advertised_ip_contents key-value pair.
    
    The key is the listeners IP address.
    
    The value is the advertised.listeners IP address or domain name.
    
    > Fill in the items that are not modified during IP address change.
```

## Examples

```bash
hcloud Kafka UpdateInstanceCrossVpcIp --cli-profile=profileName --project_id=value --instance_id=value --advertised_ip_contents.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    **Definition**
    Result of the cross-VPC access modification.
    **Range**
    - true: The cross-VPC access configuration is modified.
    - false: The cross-VPC access configuration fails to be modified.
  results.[N].advertised_ip
    string    **Definition**
    advertised.listeners IP address or domain name.
    **Range**
    N/A
  results.[N].success
    boolean    **Definition**
    Status of the broker's cross-VPC access modification.
    **Range**
    - true: The broker's cross-VPC access configuration is modified.
    - false: The broker's cross-VPC access configuration fails to be modified.
  results.[N].ip
    string    **Definition**
    Listener IP address.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "advertised_ip": "192.168.197.38",
      "ip": "192.168.197.36",
      "success": true
    },
    {
      "advertised_ip": "192.168.190.11",
      "ip": "192.168.190.11",
      "success": true
    },
    {
      "advertised_ip": "192.168.245.247",
      "ip": "192.168.245.246",
      "success": true
    }
  ],
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
