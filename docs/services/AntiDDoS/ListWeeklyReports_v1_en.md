# ListWeeklyReports

Querying Weekly Defense Statistics

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/antiddos/weekly`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --period_start_date
    optional    string    query    Start date of a seven-day period
```

## Examples

```bash
hcloud AntiDDoS ListWeeklyReports/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ddos_intercept_times
    integer    Number of DDoS attacks blocked in a week
  weekdata.[N].ddos_intercept_times
    integer    Number of DDoS attacks blocked
  weekdata.[N].ddos_blackhole_times
    integer    Number of DDoS black holes
  weekdata.[N].max_attack_bps
    integer    Maximum attack traffic
  weekdata.[N].max_attack_conns
    integer    Maximum number of attack connections
  weekdata.[N].period_start_date
    integer    Start time
  top10.[N].floating_ip_address
    string    EIP
  top10.[N].times
    integer    Number of DDoS attacks blocked
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ddos_intercept_times": 0,
  "top10": [],
  "weekdata": [
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605496722606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605583122606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605669522606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605755922606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605842322606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605928722606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1606015122606
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
