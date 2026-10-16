# ShowSystemInfo

Obtain the ManageOne SFTP access information.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration < 1min|
  |Throughput|60 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /oc/fusioncare/v1/systems`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --requestType
    required    string    body    Type of the request for obtaining SFTP interconnection information. The type is GET
  --requestURL
    required    string    body    Request interface for obtaining SFTP interconnection information. The parameter is /rest/momaintenance/v1/configuration-infos
  --requestUrlParam
    required    string    body    Parameter in the request URL for obtaining SFTP interconnection information. The parameter is ?type=AUTOOPSSFTP&version=1.0.0
  --requestParam
    optional    object    body    Request body for obtaining SFTP interconnection information. The parameter is {}
```

## Examples

1. Run `hcloud ManageOneOCHCS ShowSystemInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowSystemInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "requestParam": "value",
    "requestType": "value",
    "requestURL": "value",
    "requestUrlParam": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowSystemInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "targetIP": "xx.xx.xx.xx",
    "targetKey": "xx"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
