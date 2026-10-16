# CreateToken

Get token information.
|SLA Item|Definition|
|-----|-----|
|Request success rate| ≥ 99%|
|Availability|Tier 2|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|TP50 request latency|200 ms|
|TP99.9 request latency|500 ms|

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/logaccessservice/v1/action/token`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Auth-Password
    required    string    header    Indicates the user password. The password of the vdc_admin user can be obtained from the account list.
  --X-Auth-Username
    required    string    header    Indicates the username for obtaining a token. The internal user must be vdc_admin.
  --DsmId
    optional    string    body    Indicates the DSM ID used only during interconnection with the DSM system. The DMS ID is returned when the indicator subscription interface in China Mobile NFV Distributed Block Storage Management Interface Specifications is called.
```

## Examples

```bash
hcloud ManageOneOCHCS CreateToken --cli-profile=profileName --X-Auth-Password=value --X-Auth-Username=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "CallBackUris": [
    {
      "CallBackUri": "https://{endpoint}/dsmLog",
      "UriType": "dsmLog"
    }
  ],
  "ExpiresAt": "2016-05-30T01:00:00.000Z",
  "IssuedAt": "2016-05-30T00:00:00.000Z",
  "Token": "*******************************"
}
```

## Common Error Codes

No built-in error code data for this service.
