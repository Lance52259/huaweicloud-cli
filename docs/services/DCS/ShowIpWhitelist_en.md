# ShowIpWhitelist

This API is used to query the IP address whitelist of a specific instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instance/{{instance_id}}/whitelist`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ShowIpWhitelist --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID
  enable_whitelist
    boolean    Whether to enable the whitelist. The options are **true** and **false**.
  whitelist.[N].group_name
    string    Whitelist group name. A maximum of four groups can be created for each instance.
  whitelist.[N].ip_list.[N]
    array<string>    List of IP addresses in the whitelist group. A maximum of 20 IP addresses or IP address ranges can be added to an instance. Separate multiple IP addresses or IP address ranges with commas (,). IP address 0.0.0.0 and IP address range 0.0.0/0 are not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_whitelist": true,
  "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
  "whitelist": {
    "group_name": "test001",
    "ip_list": [
      "10.10.10.1",
      "10.10.10.2"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
