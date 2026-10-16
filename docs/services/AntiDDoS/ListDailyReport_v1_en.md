# ListDailyReport

Querying the Traffic of a Specified EIP

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}/daily`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --floating_ip_id
    required    string    path    ID corresponding to the EIP of a user
  --ip
    optional    string    query    IP address
```

## Examples

```bash
hcloud AntiDDoS ListDailyReport/v1 --cli-profile=profileName --project_id=value --floating_ip_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].period_start
    integer    Start time
  data.[N].bps_in
    integer    Inbound traffic (bit/s)
  data.[N].bps_attack
    integer    Attack traffic (bit/s)
  data.[N].total_bps
    integer    Total traffic
  data.[N].pps_in
    integer    Inbound packet rate (number of packets per second)
  data.[N].pps_attack
    integer    Attack packet rate (number of packets per second)
  data.[N].total_pps
    integer    Total packet rate
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "bps_attack": 0,
      "bps_in": 0,
      "period_start": 1606188642720,
      "pps_attack": 0,
      "pps_in": 0,
      "total_bps": 0,
      "total_pps": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
