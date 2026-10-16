# CreateFlowOutput

Creates an output of pushing streams to a third party through SRT.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/flows/outputs`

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
  --[N].cidr_whitelist.[N]
    optional    array<string>    body    IP address whitelist. A maximum of 20 IP address whitelists are supported.
  --[N].description
    optional    string    body    Output description
  --[N].destination
    optional    string    body    Ingest URL. The value can be an IP address or domain name. The maximum length is 64 characters.
  --[N].encryption.algorithm
    optional    string    body    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  --[N].encryption.key_type
    optional    string    body    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  --[N].encryption.passphrase
    optional    string    body    SRT decryption key, which is used by the flow to decrypt SRT flows.
  --[N].min_latency
    optional    integer    body    Minimum latency, in milliseconds. The value ranges from 10 to 15,000 and defaults to **2,000**.
  --[N].name
    optional    string    body    Output name. The value can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  --[N].output_status
    optional    string    body    Output status. The value can be **ENABLED** or **DISABLED**.
  --[N].port
    optional    integer    body    Port. If **ssrt-listener** is the listening port, **srt-caller** is the peer port.
  --[N].protocol
    optional    string    body    Protocol. The value can be **srt-caller** or **srt-listener**.
  --[N].stream_id
    optional    string    body    If **srt-caller** is used, **streamid** can be set.
```

## Examples

1. Run `hcloud Live CreateFlowOutput/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateFlowOutput/v1 --skeleton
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
    "name": "value",
    "output_status": "value",
    "port": 1,
    "protocol": "value",
    "stream_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value"
  }
}
```

```bash
hcloud Live CreateFlowOutput/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  flow_id
    string    Flow ID
  outputs.[N].cidr_whitelist.[N]
    array<string>    IP address whitelist. A maximum of 20 IP address whitelists are supported.
  outputs.[N].destination
    string    Ingest URL. The value can be an IP address or domain name. The maximum length is 64 characters.
  outputs.[N].name
    string    Output name. The value can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  outputs.[N].encryption.algorithm
    string    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  outputs.[N].encryption.key_type
    string    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  outputs.[N].encryption.passphrase
    string    SRT decryption key, which is used by the flow to decrypt SRT flows.
  outputs.[N].output_status
    string    Output status. The value can be **ENABLED** or **DISABLED**.
  outputs.[N].listener_address
    string    A listening address in srt-listener mode cannot be changed.
  outputs.[N].port
    integer    Port. If **ssrt-listener** is the listening port, **srt-caller** is the peer port.
  outputs.[N].protocol
    string    Protocol. The value can be **srt-caller** or **srt-listener**.
  outputs.[N].stream_id
    string    If **srt-caller** is used, **streamid** can be set.
  outputs.[N].description
    string    Output description
  outputs.[N].min_latency
    integer    Minimum latency, in milliseconds. The value ranges from 10 to 15,000 and defaults to **2,000**.
  outputs.[N].health_status
    string    Status of stream push to a third party through SRT. The options are **CONNECTED** (stream push ongoing) and **DISCONNECTED** (stream push interrupted).
  outputs.[N].type
    string    Output type
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "flow_id": "ec897482-d24b-4d64-aa39-407980902b1d",
  "outputs": [
    {
      "cidr_whitelist": [
        "0.0.0.0/0"
      ],
      "description": "aaaaa",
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
      "port": 2000,
      "protocol": "srt-caller",
      "type": "Standard output"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "outputs[0] name test has been exist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
