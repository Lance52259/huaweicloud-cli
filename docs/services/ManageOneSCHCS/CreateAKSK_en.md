# CreateAKSK

Create an AK/SK.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST "https://ip:port/rest/v3.0/aks/a69881080c5e4ea08ae9f8417e291f5f"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/v3.0/aks/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    Indicates the ID of the user for whom the AK/SK is generated. The value is a string of 1 to 36 characters.
  --region_id
    optional    string    query    AK/SK to be created for a specified region. If this parameter is left empty, the AK/SK for the central region is to be created.
  --description
    optional    string    body    Indicates the description. Angle brackets (<>) are not allowed. The value can contain 0 to 255 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS CreateAKSK --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "credential": {
    "access": "",
    "create_time": "2016-08-24T06:27:26.000062Z",
    "expires_at": "2017-08-19T06:27:26.000062Z",
    "secret": "",
    "user_id": "fbb3e886377b495ca778f4a3a937372d"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
