# ListEipDDosStatus

Querying the List of Defense Statuses of EIPs

- Service: AntiDDoS (AntiDDoS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/antiddos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ips
    optional    string    query    IP address. Both IPv4 and IPv6 addresses are supported. For example, if you enter ?ip=192.168, the defense status of EIPs corresponding to 192.168.111.1 and 10.192.168.8 is returned.
  --limit
    optional    string    query    Maximum number of returned results. The value ranges from 1 to 100.
  --offset
    optional    string    query    Offset. The value ranges from 0 to 2147483647.
  --status
    optional    string    query    Defense status, possible values:
    - normal
    - configging
    - notConfig
    - packetcleaning
    - packetdropping
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AntiDDoS ListEipDDosStatus/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS ListEipDDosStatus/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ips": "value",
    "limit": "value",
    "offset": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AntiDDoS ListEipDDosStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of elastic IPs
  ddosStatus.[N].floating_ip_id
    string    EIP ID
  ddosStatus.[N].floating_ip_address
    string    floating IP address
  ddosStatus.[N].product_type
    string    EIP type, optional range：
    - Anti-DDoS：eip belongs to Anti-DDoS
    - CNAD：eip belongs to CNAD
  ddosStatus.[N].status
    string    Protection status, optional range：
    - normal：means normal
    - configging：Indicates setting
    - notConfig：means not set
    - packetcleaning：Indicates cleaning
    - packetdropping：Represents black hole
  ddosStatus.[N].clean_threshold
    integer    cleaning threshold
  ddosStatus.[N].block_threshold
    string    black hole threshold
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ddosStatus": [
    {
      "blackhole_endtime": 0,
      "floating_ip_address": "139.9.116.167",
      "floating_ip_id": "18e6ace5-eb36-4196-a15e-1e000c24e026",
      "http_threshold": 0,
      "network_type": "EIP",
      "protect_type": "default",
      "status": "normal",
      "traffic_threshold": 99
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
