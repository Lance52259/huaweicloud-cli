# ShowProxyIpgroup

This API is used to query access control settings of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/ipgroup`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ShowProxyIpgroup --cli-profile=profileName --project_id=value --instance_id=value --proxy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable_ip_group
    boolean    Whether access control is enabled. The value can be **true** or **false**.
  type
    string    Whitelist or blacklist. Value: **white** or **black**.
  ip_group.id
    string    ID of an IP address group.
  ip_group.name
    string    Name of an IP address group.
  ip_group.ip_list.[N].ip
    string    IP address or CIDR block.
  ip_group.ip_list.[N].description
    string    Description of the IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_ip_group": false,
  "ip_group": [
    {
      "id": "a4217ac4-12cd-4fb3-acfc-db4a4a1896ea",
      "ip_group": [
        {
          "description": "proxy ipgroup",
          "ip": "192.127.0.1"
        },
        {
          "description": "proxy ipgroup",
          "ip": "192.127.0.2"
        }
      ],
      "name": "PROXY-8c72c1b6985f414da0cfbc76ad7effc1po01_elbIpGroup"
    }
  ],
  "type": "black"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
