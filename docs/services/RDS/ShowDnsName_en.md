# ShowDnsName

Querying the IPv6 domain name of an instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dns-ipv6`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    language
  --instance_id
    required    string    path    Instance ID
  --dns_type
    required    string    query    Type of the instance domain name. Currently, only 'private' is supported.
```

## Examples

```bash
hcloud RDS ShowDnsName --cli-profile=profileName --project_id=value --instance_id=value --dns_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dns_name": "2de6315e7197418fbf2fdaed59d65da1in03.ipv6.internal.cn-xianhz-1.mysql.rds-dev.myhuaweicloud.com",
  "dns_type": "private",
  "instance_id": "2de6315e7197418fbf2fdaed59d65da1in03",
  "ipv6_address": "2001:db8:a583:3:2312:c71d:6e71:c952",
  "status": "normal"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
