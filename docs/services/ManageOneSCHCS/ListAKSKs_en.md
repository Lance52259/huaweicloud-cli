# ListAKSKs

Query the AK/SK list of the current user. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/v3.0/aks/2ab7110a69b24b91861264b62ab36e23"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|240 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/v3.0/aks/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    Indicates the ID of the user for whom the AK/SK is generated. The value is a string of 1 to 36 characters.
  --query_all
    optional    boolean    query    Query all or not, the default is false.
  --region_id
    optional    string    query    AK/SK of a specified region to be queried.When query_all is set to true, the region cannot be specified and this parameter is unavailable.
```

## Examples

```bash
hcloud ManageOneSCHCS ListAKSKs --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "credentials": [
    {
      "access": "",
      "active": "Active",
      "create_time": "2016-08-19T06:22:23.838761Z",
      "down_times": 0,
      "expires_at": "2016-08-19T06:32:23.838761Z",
      "finish": true,
      "id": "40fc2f31626496910303b57c603344afbad95eea8a898fed7f679927c2ce558f",
      "region_ids": [
        "region_id1",
        "region_id2"
      ],
      "user_id": "fbb3e886377b495ca778f4a3a937372d"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
