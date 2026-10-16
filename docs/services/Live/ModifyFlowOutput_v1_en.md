# ModifyFlowOutput

Updates an output of pushing streams to a third party through SRT.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/flows/outputs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --flow_id
    required    string    query    Flow ID
  --output_name
    required    string    query    Output name
  --cidr_whitelist.[N]
    optional    array<string>    body    IP address whitelist. A maximum of 20 IP address whitelists are supported.
  --description
    optional    string    body    Output description
  --destination
    optional    string    body    Ingest URL. The value can be an IP address or domain name. The maximum length is 64 characters.
  --encryption.algorithm
    optional    string    body    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  --encryption.key_type
    optional    string    body    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  --encryption.passphrase
    optional    string    body    SRT decryption key, which is used by the flow to decrypt SRT flows.
  --min_latency
    optional    integer    body    Minimum latency, in milliseconds. The value ranges from 10 to 15,000 and defaults to **2,000**.
  --output_status
    optional    string    body    Output status. The value can be **ENABLED** or **DISABLED**.
  --port
    optional    integer    body    Port
  --stream_id
    optional    string    body    If **srt-caller** is used, **streamid** can be set.
```

## Examples

1. Run `hcloud Live ModifyFlowOutput/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyFlowOutput/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cidr_whitelist": [
      {}
    ],
    "description": "value",
    "destination": "value",
    "encryption": {
      "algorithm": "value",
      "key_type": "value",
      "passphrase": "value"
    },
    "min_latency": 1,
    "output_status": "value",
    "port": 1,
    "stream_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value",
    "output_name": "value"
  }
}
```

```bash
hcloud Live ModifyFlowOutput/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cidr_whitelist.[N]
    array<string>    IP address whitelist. A maximum of 20 IP address whitelists are supported.
  destination
    string    Ingest URL. The value can be an IP address or domain name. The maximum length is 64 characters.
  name
    string    Output name. The value can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  encryption.algorithm
    string    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  encryption.key_type
    string    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  encryption.passphrase
    string    SRT decryption key, which is used by the flow to decrypt SRT flows.
  output_status
    string    Output status. The value can be **ENABLED** or **DISABLED**.
  listener_address
    string    A listening address in srt-listener mode cannot be changed.
  port
    integer    Port. If **ssrt-listener** is the listening port, **srt-caller** is the peer port.
  protocol
    string    Protocol. The value can be **srt-caller** or **srt-listener**.
  stream_id
    string    If **srt-caller** is used, **streamid** can be set.
  description
    string    Output description
  min_latency
    integer    Minimum latency, in milliseconds. The value ranges from 10 to 15,000 and defaults to **2,000**.
  health_status
    string    Status of stream push to a third party through SRT. The options are **CONNECTED** (stream push ongoing) and **DISCONNECTED** (stream push interrupted).
  type
    string    Output type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cidr_whitelist": [
    "0.0.0.0/0"
  ],
  "description": "ccccc",
  "destination": "10.10.10.10",
  "encryption": {
    "algorithm": "aes256",
    "key_type": "srt-password",
    "passphrase": "******"
  },
  "health_status": "DISCONNECTED",
  "min_latency": 1000,
  "name": "test",
  "output_status": "ENABLED",
  "port": 2001,
  "protocol": "srt-caller"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "output_name test not exist in flow"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
