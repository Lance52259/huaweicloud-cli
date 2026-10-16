# UpdateIpAuthList

Modifies the IP address ACL of an ingest or streaming domain name. Currently, only IPv4 addresses are supported.
- Blacklist: Specified IP addresses or network segments are not allowed.
- Whitelist: Only specified IP addresses or network segments are allowed.
- Default: All IP addresses or network segments are allowed.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/guard/ip`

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
  --auth_type
    required    string    body    Authentication mode.
    The options are as follows:
    - **WHITE**: IP address whitelist authentication.
    - **BLACK**: IP address blacklist authentication.
    - **NONE**: No authentication is performed.
  --domain
    required    string    body    Ingest or streaming domain name.
  --ip_auth_list
    required    string    body    IP address blacklist. Use semicolons (;) to separate IP addresses, for example, 192.168.0.0;192.168.0.8. A maximum of 100 IP addresses are allowed. IP network segments can be added. For example, 127.0.0.1/24 indicates that the first 24 bits of a subnet mask are valid. That is, 8bit (32–24) is used to indicate the host ID. The subnet can contain 254 hosts (28 – 2). Therefore, 127.0.0.1/24 indicates that the IP network segment ranges from 127.0.0.1 to 127.0.0.255.
```

## Examples

1. Run `hcloud Live UpdateIpAuthList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateIpAuthList/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_type": "value",
    "domain": "value",
    "ip_auth_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live UpdateIpAuthList/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
