# ShowIpInfo

This API is used to query IP address information.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/ip-info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ips
    required    string    query    Specifies the list of IP addresses. Enter up to 20 IP addresses and separate them with commas (,).
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN ShowIpInfo/v2 --cli-profile=profileName --ips=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cdn_ips.[N].ip
    string    Specifies the IP address to be queried.
  cdn_ips.[N].belongs
    boolean    Specifies whether the IP address is that of a HUAWEI CLOUD CDN node.
  cdn_ips.[N].region
    string    Specifies the region of the IP address.
  cdn_ips.[N].isp
    string    Specifies the carrier.
  cdn_ips.[N].platform
    string    Specifies the platform.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cdn_ips": [
    {
      "belongs": true,
      "ip": "192.168.1.1",
      "isp": "Dianxin",
      "platform": null,
      "region": "Sichuan"
    },
    {
      "belongs": false,
      "ip": "192.168.1.2",
      "isp": null,
      "platform": null,
      "region": "Unknown"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
