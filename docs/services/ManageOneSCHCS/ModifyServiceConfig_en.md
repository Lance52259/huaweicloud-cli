# ModifyServiceConfig

Modify service configuration information

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"service_name": "moVpcService3","config": {"support_regions": ["12321","PUDS"],"maintenance_service": ["vpn","VDC"],"token_ignore_paths_regex": "sdfsd","auth_ignore_paths_regex": "\\\\\\","session_touch_ignor": null,"csrf_methods": ["get","PUT"]}}" -X PUT "https://{endpoint}/silvan/rest/v1.0/service-config/{service_name}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/service-config/{{service_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --service_name
    required    string    path    Indicates the service name,this parameter corresponds to the name parameter in the service table.The value is a string of 1 to 255 characters without < or >
  --region_id
    optional    string    query    region Id.
  --service_name
    required    string    body    Indicates the service name,this parameter corresponds to the name parameter in the service table.The value is a string of 1 to 255 characters without < or >
  --config.auth_ignore_paths_regex
    optional    string    body    Indicates the regular expression of the URI that does not require authentication.with a length ranging from 0 to 2048
  --config.csrf_ignore_paths_regex
    optional    string    body    Indicates the regular expression of the URI that does not require csrf check.with a length ranging from 0 to 2048
  --config.csrf_methods.[N]
    optional    array<string>    body    Indicates the CSRF verification method.
  --config.extend_param
    optional    string    body    An extension field that holds service configuration parameters that the cf2.0 can return to the website. Format is a JSON string.with a length ranging from 0 to 4096
  --config.maintenance_service.[N]
    optional    array<string>    body    Indicates the list of services in the maintenance status.
  --config.session_touch_ignore
    optional    string    body    Indicates the regular expression that does not affect session expiration. Often used for timing interfaces.with a length ranging from 0 to 2048
  --config.support_regions.[N]
    optional    array<string>    body    Indicates the regions supported by the service. If this parameter is left empty, all regions are supported.
  --config.token_ignore_paths_regex
    optional    string    body    Indicates the regular expression of the request URI that does not require token authentication.with a length ranging from 0 to 2048
  --region_id
    optional    string    body    Region Id, The value is a string of 1 to 50 characters without < or >
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyServiceConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyServiceConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config": {
      "auth_ignore_paths_regex": "value",
      "csrf_ignore_paths_regex": "value",
      "csrf_methods": [
        {}
      ],
      "extend_param": "value",
      "maintenance_service": [
        {}
      ],
      "session_touch_ignore": "value",
      "support_regions": [
        {}
      ],
      "token_ignore_paths_regex": "value"
    },
    "region_id": "value",
    "service_name": "value"
  },
  "path": {
    "service_name": "value"
  },
  "query": {
    "region_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyServiceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
