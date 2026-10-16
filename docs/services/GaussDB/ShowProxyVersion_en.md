# ShowProxyVersion

This API is used to query the minor version of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/{{engine_name}}/proxy-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --engine_name
    required    string    path    engine
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
```

## Examples

1. Run `hcloud GaussDB ShowProxyVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowProxyVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "engine_name": "value",
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowProxyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current_version
    string    Current version of the proxy instance.
  latest_version
    string    Latest version of the proxy instance.
  can_upgrade
    boolean    Whether the proxy instance can be upgraded.
  risk.level
    integer    **Definition**
    
    Risk level.
    
    **Range**
    **1**: level-1 risk
  risk.suggest
    string    **Definition**
    
    Upgrade reason.
    
    **Range**
    
    N/A
  risk.influence
    string    **Definition**
    
    Upgrade impact.
    
    **Range**
    
    N/A
  risk.guidance
    string    **Definition**
    
    Upgrade guide.
    
    **Range**
    
    N/A
  risk.service_impact_duration
    string    **Definition**
    
    Estimated impact duration.
    
    **Range**
    
    N/A
  risk.upgrade_duration
    string    **Definition**
    
    Estimated upgrade duration.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_upgrade": true,
  "current_version": "2.23.12.000",
  "latest_version": "2.24.03.000",
  "risk": {
    "guidance": "https://support.huaweicloud.com/usermanual-taurusdb/taurusdb_11_0044.html",
    "influence": "The upgrade will restart the instance, and the service may experience a brief interruption of up to 30 seconds. Please try to perform this operation during off-peak business hours, and ensure that your application has an automatic reconnection mechanism.",
    "level": 1,
    "service_impact_duration": "Within 30 seconds.",
    "suggest": "This kernel version has performance issues. The latest version has optimized this issue. It is recommended that customers upgrade to the latest version during off-peak business hours. If you have any questions about the above risks or version information, you can log in to the Huawei Cloud official website to submit a service ticket for consultation.",
    "upgrade_duration": "5-10 minutes."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
