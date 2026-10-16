# SetRefererChain

You can configure a referer validation access control list (ACL), based on which Live will identify and filter access requests of users. Only qualified users can access the content.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/guard/referer-chain`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    body    Domain name
  --guard_switch
    required    string    body    Whether to enable referer validation. **true**: enable; **false**: disable.
  --referer_auth_list.[N]
    optional    array<string>    body    Domain name list. Each domain name is a regular expression. A maximum of 100 domain names can be included and separated by semicolons (;). This parameter is mandatory when **guard_switch** is set to **true**.
  --referer_config_empty
    optional    string    body    Whether the referer header is included. **true**: included; **false**: not included. This parameter is mandatory when **guard_switch** is set to **true**.
  --referer_white_list
    optional    string    body    Whether it is a referer whitelist. **true**: whitelist; **false**: blacklist. This parameter is mandatory when **guard_switch** is set to **true**.
```

## Examples

1. Run `hcloud Live SetRefererChain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live SetRefererChain/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domain": "value",
    "guard_switch": "value",
    "referer_auth_list": [
      {}
    ],
    "referer_config_empty": "value",
    "referer_white_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live SetRefererChain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
