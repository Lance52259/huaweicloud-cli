# ListFrozenInfo

This API is used to querying tenant freezing information.

call the sample for curl:
```
curl -ikv -H "Content-Type:application/json" "X-Auth-Token:$token" -X GET "https://ip:port/rest/cbc/cbccustmgrservice/v1/customer/frozen?customerId=b31a2d3cc658437ea8b98aa8a10e8f91"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/cbc/cbccustmgrservice/v1/customer/frozen`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language option, which can be zh-cn or en-us. The default value is en-us.
  --customerId
    required    string    query    domain id
```

## Examples

```bash
hcloud ManageOneSCHCS ListFrozenInfo --cli-profile=profileName --customerId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "frozenInfos": [
    {
      "operatorId": "system",
      "priority": "30",
      "reason": "Arrears freeze",
      "status": 1,
      "statusMsg": "[ { \"msgType\": \"POP\", \"msgContent\": \"Your account has been restricted and cannot purchase cloud services.\", \"title\": \"Submitting a work order\", \"href\": \"https://XXX\" } ]",
      "type": 3,
      "updateTime": "2024-07-04T09:13:59Z"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
