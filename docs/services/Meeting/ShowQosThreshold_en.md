# ShowQosThreshold

* This API is used to query the threshold of a specific QoS type in an enterprise.
* Permission role = Premium/Standard edition enterprise + Administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/metrics/conference/threshold`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --thresholdType
    required    string    query    Threshold type.
    * AUDIO: audio threshold.
    * VIDEO: video threshold.
    * SCREEN: screen sharing threshold.
    * CPU: CPU threshold.
```

## Examples

```bash
hcloud Meeting ShowQosThreshold --cli-profile=profileName --X-Access-Token=value --thresholdType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  latency.receiving
    integer    Custom Rx threshold, in milliseconds.
  latency.receivingDefault
    integer    Default Rx threshold, in milliseconds.
  latency.sending
    integer    Custom Tx threshold, in milliseconds.
  latency.sendingDefault
    integer    Default Tx threshold, in milliseconds.
  jitter.receiving
    integer    Custom Rx threshold, in milliseconds.
  jitter.receivingDefault
    integer    Default Rx threshold, in milliseconds.
  jitter.sending
    integer    Custom Tx threshold, in milliseconds.
  jitter.sendingDefault
    integer    Default Tx threshold, in milliseconds.
  packetLoss.receiving
    integer    Custom Rx threshold, in percentage (%).
  packetLoss.receivingDefault
    integer    Default Rx threshold, in percentage (%).
  packetLoss.sending
    integer    Custom Tx threshold, in percentage (%).
  packetLoss.sendingDefault
    integer    Default Tx threshold, in percentage (%).
  clientCpuMax.cpu
    integer    Custom CPU threshold, in percentage (%).
  clientCpuMax.cpuDefault
    integer    Default CPU threshold, in percentage (%).
  systemCpuMax.cpu
    integer    Custom CPU threshold, in percentage (%).
  systemCpuMax.cpuDefault
    integer    Default CPU threshold, in percentage (%).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jitter": {
    "receiving": 500,
    "receivingDefault": 800,
    "sending": 500,
    "sendingDefault": 800
  },
  "latency": {
    "receiving": 500,
    "receivingDefault": 800,
    "sending": 500,
    "sendingDefault": 800
  },
  "packetLoss": {
    "receiving": 20,
    "receivingDefault": 50,
    "sending": 20,
    "sendingDefault": 50
  }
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
