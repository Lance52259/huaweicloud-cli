# ListNameServers

This API is used to query name servers.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/nameservers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region
    optional    string    query    Region ID. When you query a public name server, leave this parameter blank. Exact search will work. This parameter is left blank by default.
  --type
    optional    string    query    Type of the name server.
    
    Value options:
    
    - **public** indicates a public name server.
    - **private** indicates a private name server.
    
    Exact search will work. This parameter is left blank by default.
```

## Examples

```bash
hcloud DNS ListNameServers --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nameservers.[N].type
    string    Type of the name server. The value can be **public** or **private**. If this parameter is left blank, all types of name servers will be queried.
    **public** indicates name servers of public zones. **private** indicates name servers of private zones.
  nameservers.[N].region
    string    The region ID. When you query name servers of public zones, leave this parameter blank.
  nameservers.[N].ns_records.[N].hostname
    string    The host name. When you query name servers of private zones, leave this parameter blank.
  nameservers.[N].ns_records.[N].address
    string    The name server address. When you query name servers of public zones, leave this parameter blank.
  nameservers.[N].ns_records.[N].priority
    integer    The priority of the name server. Example: If the priority of a name server is set to **1**, it is used to resolve domain names in the first priority.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nameservers": [
    {
      "ns_records": [
        {
          "hostname": "ns1.huawei.com.",
          "priority": 1
        },
        {
          "hostname": "ns2.huawei.com.",
          "priority": 2
        }
      ],
      "region": null,
      "type": "public"
    },
    {
      "ns_records": [
        {
          "address": "100.125.1.0",
          "priority": 1
        },
        {
          "address": "100.125.1.1",
          "priority": 2
        }
      ],
      "region": "xxx",
      "type": "private"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
