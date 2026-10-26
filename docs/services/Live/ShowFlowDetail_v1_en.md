# ShowFlowDetail

Queries flow details.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/flows/detail`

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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowFlowDetail/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowFlowDetail/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ShowFlowDetail/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Flow name
  region
    string    Region
  sources.[N].source_listener_address
    string    Ingest URL
  sources.[N].source_listener_port
    integer    Port that pulls streams. **2077** and **2088** are not allowed.
  sources.[N].stream_id
    string    **streamid** of SRT stream pull
  sources.[N].min_latency
    integer    Minimum latency, in millisecond.
  sources.[N].cidr_whitelist.[N]
    array<string>    CIDR IP whitelist
  sources.[N].description
    string    Description
  sources.[N].protocol
    string    Protocol
  sources.[N].name
    string    Input resource name
  sources.[N].decryption.algorithm
    string    Encryption algorithm. AES128 indicates that the encryption algorithm is aes-128, aes192 indicates that the encryption algorithm is aes-192, and aes256 indicates that the encryption algorithm is AES-256.
  sources.[N].decryption.key_type
    string    Specifies the key type. The options are speke, static-key, and srt-password, respectively. Currently, only the srt-password type is supported.
  sources.[N].decryption.passphrase
    string    SRT decryption key, which is used by the flow to decrypt SRT flows.
  sources.[N].health_status
    string    Stream forwarding status
  status
    string    Status
  flow_id
    string    Flow ID
  outputs.[N].name
    string    Name
  outputs.[N].type
    string    Type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flow_id": "ec897482-d24b-4d64-aa39-407980902b1d",
  "name": "ccccccc",
  "region": "cn-north-5",
  "sources": [
    {
      "decryption": {
        "algorithm": "aes256",
        "key_type": "srt-password",
        "passphrase": "******"
      },
      "description": "ccccccc",
      "name": "ccccccc",
      "protocol": "srt-caller",
      "source_listener_address": "10.10.10.10",
      "source_listener_port": 5000
    }
  ],
  "status": "ACTIVE"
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
