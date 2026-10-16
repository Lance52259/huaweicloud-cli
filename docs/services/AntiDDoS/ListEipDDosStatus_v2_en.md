# ListEipDDosStatus

Querying the List of Defense Statuses of EIPs

- Service: AntiDDoS (AntiDDoS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/antiddos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud AntiDDoS ListEipDDosStatus/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS ListEipDDosStatus/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud AntiDDoS ListEipDDosStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
