# CreateFlows

Creates a flow.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/flows`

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
  --name
    required    string    body    Flow name
  --region
    required    string    body    Region
  --sources.[N].name
    required    string    body    Input resource name
  --sources.[N].protocol
    required    string    body    Protocol
  --sources.[N].cidr_whitelist.[N]
    optional    array<string>    body    CIDR IP whitelist
  --sources.[N].decryption.algorithm
    optional    string    body    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  --sources.[N].decryption.key_type
    optional    string    body    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  --sources.[N].decryption.passphrase
    optional    string    body    SRT decryption key, which is used by the flow to decrypt SRT flows.
  --sources.[N].description
    optional    string    body    Description
  --sources.[N].health_status
    optional    string    body    Stream forwarding status
  --sources.[N].min_latency
    optional    integer    body    Minimum latency, in millisecond.
  --sources.[N].source_listener_address
    optional    string    body    Ingest URL
  --sources.[N].source_listener_port
    optional    integer    body    Port that pulls streams. **2077** and **2088** are not allowed.
  --sources.[N].stream_id
    optional    string    body    **streamid** of SRT stream pull
```

## Examples

1. Run `hcloud Live CreateFlows/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateFlows/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "region": "value",
    "sources": [
      {
        "cidr_whitelist": [
          {}
        ],
        "decryption": {
          "algorithm": "value",
          "key_type": "value",
          "passphrase": "value"
        },
        "description": "value",
        "health_status": "value",
        "min_latency": 1,
        "name": "value",
        "protocol": "value",
        "source_listener_address": "value",
        "source_listener_port": 1,
        "stream_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CreateFlows/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  flow.name
    string    Flow name
  flow.region
    string    Region
  flow.sources.[N].source_listener_address
    string    Ingest URL
  flow.sources.[N].source_listener_port
    integer    Port that pulls streams. **2077** and **2088** are not allowed.
  flow.sources.[N].stream_id
    string    **streamid** of SRT stream pull
  flow.sources.[N].min_latency
    integer    Minimum latency, in millisecond.
  flow.sources.[N].cidr_whitelist.[N]
    array<string>    CIDR IP whitelist
  flow.sources.[N].description
    string    Description
  flow.sources.[N].protocol
    string    Protocol
  flow.sources.[N].name
    string    Input resource name
  flow.sources.[N].decryption.algorithm
    string    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  flow.sources.[N].decryption.key_type
    string    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  flow.sources.[N].decryption.passphrase
    string    SRT decryption key, which is used by the flow to decrypt SRT flows.
  flow.sources.[N].health_status
    string    Stream forwarding status
  flow.status
    string    Status
  flow.flow_id
    string    Flow ID
  flow.outputs.[N].name
    string    Name
  flow.outputs.[N].type
    string    Type
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "flow": {
    "flow_id": "fcbc63d1",
    "name": "test_caller",
    "region": "cn-north-5",
    "sources": [
      {
        "cidr_whitelist": [
          "0.0.0.0/32",
          "192.168.0.1/16"
        ],
        "decryption": {
          "algorithm": "aes256",
          "key_type": "srt-password",
          "passphrase": "******"
        },
        "description": "test_caller",
        "min_latency": 2000,
        "name": "test_caller",
        "protocol": "srt-caller",
        "source_listener_address": "srt://100.11.10.10",
        "source_listener_port": 5000
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.103011018",
  "error_msg": "The resource to create is already exists"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
