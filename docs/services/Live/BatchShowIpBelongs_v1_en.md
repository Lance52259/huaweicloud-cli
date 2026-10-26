# BatchShowIpBelongs

Queries the homing information of the IP address of a CDN PoP.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cdn/ip-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --ip
    required    array<string>    query    Specifies the list of IP addresses, which can contain up to 20 IP addresses.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live BatchShowIpBelongs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live BatchShowIpBelongs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live BatchShowIpBelongs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cdn_ips.[N].ip
    string    Specifies the IP address to be queried.
  cdn_ips.[N].belongs
    boolean    Indicates whether the CDN PoP is on [Huawei Cloud](tag: hws)[CMCC](tag:cmcc).
    - true: The CDN PoP is on [Huawei Cloud](tag: hws)[CMCC](tag:cmcc).
    - false: The CDN PoP is not on [Huawei Cloud](tag: hws)[CMCC](tag:cmcc).
  cdn_ips.[N].region
    string    Specifies the homing information of an IP address. **Unknown** indicates that the homing information is unknown.
  cdn_ips.[N].isp
    string    Specifies the carrier. If the homing information of the IP address is unknown, **null** is returned for this field.
  cdn_ips.[N].platform
    string    Platform name. If the platform name is unknown, null is returned for this field.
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
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LIVE.100011005",
  "error_msg": "Server internal error, please try again later or contact customer service staff to help solve"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
