# ListPeak

Querying DDoS Statistics

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/aad/instances/{{instance_id}}/{{ip}}/ddos-statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --instance_id
    required    string    path    instance id
  --ip
    required    string    path    ip
  --end_time
    required    string    query    end time
  --start_time
    required    string    query    start time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD ListPeak/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD ListPeak/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "ip": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD ListPeak/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attack_kbps_peak
    number    attack peak
  in_kbps_peak
    number    flow peak
  ddos_count
    number    the count of DDoS attacks
  timestamp
    number    timestamp of attack peak
  vip
    string    the ip of AAD instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attack_kbps_peak": 200000000,
  "ddos_count": 24691,
  "in_kbps_peak": 0,
  "timestamp": 1671415200000,
  "vip": "100.10.10.10"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
