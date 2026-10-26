# ModifyFlowSources

Modifies a flow source.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/flows/sources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --source_name
    required    string    query    Flow source name
  --source.name
    required    string    body    Input resource name
  --source.protocol
    required    string    body    Protocol
  --source.cidr_whitelist.[N]
    optional    array<string>    body    CIDR IP whitelist
  --source.decryption.algorithm
    optional    string    body    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  --source.decryption.key_type
    optional    string    body    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  --source.decryption.passphrase
    optional    string    body    SRT decryption key, which is used by the flow to decrypt SRT flows.
  --source.description
    optional    string    body    Description
  --source.health_status
    optional    string    body    Stream forwarding status
  --source.min_latency
    optional    integer    body    Minimum latency, in millisecond.
  --source.source_listener_address
    optional    string    body    Ingest URL
  --source.source_listener_port
    optional    integer    body    Port that pulls streams. **2077** and **2088** are not allowed.
  --source.stream_id
    optional    string    body    **streamid** of SRT stream pull
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ModifyFlowSources/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyFlowSources/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "source": {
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
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value",
    "source_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ModifyFlowSources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flow_id
    string    Flow ID
  source.source_listener_address
    string    Ingest URL
  source.source_listener_port
    integer    Port that pulls streams. **2077** and **2088** are not allowed.
  source.stream_id
    string    **streamid** of SRT stream pull
  source.min_latency
    integer    Minimum latency, in millisecond.
  source.cidr_whitelist.[N]
    array<string>    CIDR IP whitelist
  source.description
    string    Description
  source.protocol
    string    Protocol
  source.name
    string    Input resource name
  source.decryption.algorithm
    string    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  source.decryption.key_type
    string    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  source.decryption.passphrase
    string    SRT decryption key, which is used by the flow to decrypt SRT flows.
  source.health_status
    string    Stream forwarding status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flow_id": "ec897482-d24b-4d64-aa39-407980902b1d",
  "source": {
    "decryption": {
      "algorithm": "aes256",
      "key_type": "srt-password",
      "passphrase": "******"
    },
    "description": "test",
    "name": "test",
    "protocol": "srt-caller",
    "source_listener_address": "10.10.10.10",
    "source_listener_port": 5000
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "flow_id not exist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
