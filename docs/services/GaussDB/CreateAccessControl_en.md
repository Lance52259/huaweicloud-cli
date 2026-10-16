# CreateAccessControl

This API is used to configure access control rules.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/access-control`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
  --ip_list.[N].ip
    required    string    body    IP address or CIDR block.
  --type
    required    string    body    Access control method.
    Value:
    - **white**: whitelist
    - **black**: blacklist
  --ip_list.[N].description
    optional    string    body    Remarks. Character length: 0–50. Angle brackets (<>) are not allowed.
```

## Examples

1. Run `hcloud GaussDB CreateAccessControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateAccessControl --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ip_list": [
      {
        "description": "value",
        "ip": "value"
      }
    ],
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateAccessControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  open_access_control
    boolean    Whether access control is enabled.
    Range:
    - **true**: enabled
    - **false**: disabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "open_access_control": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
