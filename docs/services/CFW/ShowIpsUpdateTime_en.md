# ShowIpsUpdateTime

This API is used to obtain the IPS rule update time.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ips-rule/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ShowIpsUpdateTime --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].ips_type
    integer    IPS type. Its value can be **0** (basic defense) or **1** (virtual patch).
  data.[N].ips_version
    string    IPS rule version.
  data.[N].update_time
    integer    IPS update timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "ips_type": 0,
      "ips_version": "3.0.235",
      "update_time": 1733816977000
    },
    {
      "ips_type": 1,
      "ips_version": "3.0.220",
      "update_time": 1733816960000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
