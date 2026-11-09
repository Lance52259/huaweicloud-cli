# SetQosThreshold

* This API is used to configure thresholds of specific QoS types in an enterprise.
* Permission role = Premium/Standard edition enterprise + Administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/metrics/conference/threshold`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --thresholdType
    required    string    query    Threshold type.
    * AUDIO: audio threshold.
    * VIDEO: video threshold.
    * SCREEN: screen sharing threshold.
    * CPU: CPU threshold.
  --clientCpuMax.cpu
    optional    integer    body    CPU threshold, in percentage (%).
    Value range: 0 to 100.
  --jitter.receiving
    optional    integer    body    Rx threshold, in milliseconds.
    Value range: 0 to 10000.
  --jitter.sending
    optional    integer    body    Tx threshold, in milliseconds.
    Value range: 0 to 10000.
  --latency.receiving
    optional    integer    body    Rx threshold, in milliseconds.
    Value range: 0 to 10000.
  --latency.sending
    optional    integer    body    Tx threshold, in milliseconds.
    Value range: 0 to 10000.
  --packetLoss.receiving
    optional    integer    body    Rx threshold, in percentage (%).
    Value range: 0 to 100.
  --packetLoss.sending
    optional    integer    body    Tx threshold, in percentage (%).
    Value range: 0 to 100.
  --systemCpuMax.cpu
    optional    integer    body    CPU threshold, in percentage (%).
    Value range: 0 to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SetQosThreshold --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetQosThreshold --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clientCpuMax": {
      "cpu": 50
    },
    "jitter": {
      "receiving": 50,
      "sending": 50
    },
    "latency": {
      "receiving": 50,
      "sending": 50
    },
    "packetLoss": {
      "receiving": 50,
      "sending": 50
    },
    "systemCpuMax": {
      "cpu": 50
    }
  },
  "query": {
    "thresholdType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SetQosThreshold --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Return code.
  message
    string    Response message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "0",
  "message": "OK"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
