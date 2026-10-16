# ShowInternalChannelVpcepApi

This API is used to obtain an inference VPC access channel.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/internal-channel-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowInternalChannelVpcepApi --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dns_domain_name
    string    Access domain name displayed in the usage guide and used to add private DNS resolution
  vpcep_info.[N].vpcep_service_id
    string    VPCEP service ID of the VPC access channel
  vpcep_info.[N].vpcep_service_name
    string    VPCEP service name of the VPC access channel
  vpcep_info.[N].service_port
    integer    Port of the VPC access channel
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dns_domain_name": "xxx.xxx.com",
  "vpcep_info": [
    {
      "service_port": 443,
      "vpcep_service_id": "2275xxxx-c96f-4xxx-820c-c7xxxxxa7899",
      "vpcep_service_name": "cn-nxxxx-x.vpcepname.2275xxxx-c96f-4xxx-820c-c7xxxxxa7899"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ModelArts.0203",
  "error_msg": "Invalid token."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
