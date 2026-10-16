# ListDomainResolveIp

This API is used to obtain the domain name resolution result.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v2/{{project_id}}/rule/domain/resolve-ip-list/{{domain_address_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_address_id
    required    string    path    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --address_type
    optional    string    query    **Definition**
    IP address type, which can be IPv4 or IPv6.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ListDomainResolveIp --cli-profile=profileName --project_id=value --domain_address_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.excess_ip.[N]
    array<string>    **Definition**
    List of excess IP addresses.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.parsed_success_ip.[N]
    array<string>    **Definition**
    List of IP addresses that are successfully resolved.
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
{
  "data": {
    "excess_ip": [],
    "parsed_success_ip": [
      "100.93.12.160"
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
