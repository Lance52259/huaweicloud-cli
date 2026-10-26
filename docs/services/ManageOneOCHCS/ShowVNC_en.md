# ShowVNC

Query the configuration of VNC domain names from the system.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/regions/{{region_id}}/vnc-info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region_id
    required    string    path    In HUAWEI CLOUD Stack scenarios, this parameter indicates the region ID. The value can contain 0 to 32 characters. In NFVI scenarios, this parameter indicates the resource pool ID. The value can contain 0 to 64 characters.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowVNC --cli-profile=profileName --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vnc_info": {
    "external": {
      "ip_version": "6",
      "ipv4": "x.x.x.x",
      "is_support": "True"
    },
    "internal": {
      "ip_version": "4",
      "ipv4": "x.x.x.x",
      "is_support": "True"
    }
  }
}
```

## Common Error Codes

No built-in error code data for this service.
