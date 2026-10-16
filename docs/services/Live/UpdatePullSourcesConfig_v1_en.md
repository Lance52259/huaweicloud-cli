# UpdatePullSourcesConfig

Modifies origin pull settings.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain/pull-sources`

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
  --play_domain
    required    string    body    Streaming domain name.
  --source_type
    required    string    body    Origin pull method.
    
    The options are as follows:
    - **domain**: Origin pull from the customer's origin server. The origin server address is in the domain name format. Multiple domain names for origin pull can be configured. If origin pull fails, domain names are polled based on the configured sequence until origin pull succeeds.
    - **ipaddr**: Origin pull from the customer's origin server. The origin server address is in the IP address format. Multiple IP addresses for origin pull can be configured. If origin pull fails, IP addresses are polled based on the configured sequence until origin pull succeeds. A maximum of one domain name for origin pull can be configured. During origin pull, set the header of **httpflv HOST** and the **RTMP tcurl** field to the configured domain name, respectively. Otherwise, the current IP address is used as the **HOST**.
    - **huawei**: Origin pull from the Huawei origin server. The default value after the domain name is created is used.
  --additional_args.{*}
    optional    string    body    Parameter carried in the URL for origin pull from the customer's origin server.
  --scheme
    optional    string    body    Origin pull protocol. This parameter is mandatory when the origin pull method is not **huawei**.
    
    The options are as follows:
    - http
    - rtmp
  --source_port
    optional    integer    body    Origin pull port.
  --sources.[N]
    optional    array<string>    body    Domain names for origin pull. A maximum of 10 domain names are allowed.
    - This parameter is mandatory when the value is **domain**. If multiple domain names are configured and origin pull fails, domain names are polled based on the configured sequence until origin pull succeeds.
    - A maximum of one domain name for origin pull can be configured when the value is **ipaddr**. During origin pull, set the header of **httpflv HOST** and the **RTMP tcurl** field to the configured domain name, respectively. Otherwise, the current IP address is used as the **HOST**.
  --sources_ip.[N]
    optional    array<string>    body    IP addresses for origin pull. A maximum of 10 IP addresses are allowed. This parameter is mandatory when the value is **ipaddr**. If multiple IP addresses are configured and origin pull fails, IP addresses are polled based on the configured sequence until origin pull succeeds.
```

## Examples

1. Run `hcloud Live UpdatePullSourcesConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdatePullSourcesConfig/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "additional_args": {
      "{*}": "value"
    },
    "play_domain": "value",
    "scheme": "value",
    "source_port": 1,
    "source_type": "value",
    "sources": [
      {}
    ],
    "sources_ip": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live UpdatePullSourcesConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
