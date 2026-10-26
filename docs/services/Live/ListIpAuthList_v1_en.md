# ListIpAuthList

Queries the IP address blacklist or whitelist of an ingest or streaming domain name.
- Blacklist: Specified IP addresses or network segments are not allowed.
- Whitelist: Only specified IP addresses or network segments are allowed.
- Default: All IP addresses or network segments are allowed.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/guard/ip`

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
  --domain
    required    string    query    Ingest or streaming domain name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListIpAuthList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListIpAuthList/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListIpAuthList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Ingest or streaming domain name.
  auth_type
    string    Authentication mode.
    The options are as follows:
    - **WHITE**: IP address whitelist authentication.
    - **BLACK**: IP address blacklist authentication.
    - **NONE**: No authentication is performed.
  ip_auth_list
    string    IP address blacklist. Use semicolons (;) to separate IP addresses, for example, 192.168.0.0;192.168.0.8. A maximum of 100 IP addresses are allowed. IP network segments can be added. For example, 127.0.0.1/24 indicates that the first 24 bits of a subnet mask are valid. That is, 8bit (32–24) is used to indicate the host ID. The subnet can contain 254 hosts (28 – 2). Therefore, 127.0.0.1/24 indicates that the IP network segment ranges from 127.0.0.1 to 127.0.0.255.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_type": "WHITE",
  "domain": "play.example.huawei.com",
  "ip_auth_list": "192.168.0.0;192.168.0.8"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
