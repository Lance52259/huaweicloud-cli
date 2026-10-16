# ListLoginWhiteIp

This API is used to query the SSH login IP address whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/login-white-ip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --white_ip
    optional    string    query    Whitelisted IP address or IP CIDR block. An IP CIDR block consists of an IP address and a mask, which are separated by a slash (/).
```

## Examples

```bash
hcloud HSS ListLoginWhiteIp --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of SSH login IP address whitelists
  data_list.[N].enabled
    boolean    Whitelist status. The options are as follows:
      - **true**: enabled
      - **false**: disabled
  data_list.[N].white_ip
    string    Whitelisted IP address or IP CIDR block. An IP CIDR block consists of an IP address and a mask, which are separated by a slash (/).
  data_list.[N].total_num
    integer    Total number of server IDs
  data_list.[N].host_id_list.[N]
    array<string>    Server ID list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "enabled": true,
      "host_id_list": [
        "81***56f-6264-4d3f-9c81-be8e93****ce6"
      ],
      "total_num": 1,
      "white_ip": "192.78.***.0/255.255.255.0"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
