# ShowRefererChain

Queries referer validation ACLs.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/guard/referer-chain`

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
    required    string    query    Streaming domain name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowRefererChain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowRefererChain/v1 --skeleton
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
hcloud Live ShowRefererChain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Domain name
  guard_switch
    string    Whether to enable referer validation. **true**: enable; **false**: disable.
  referer_config_empty
    string    Whether the referer header is included. **true**: included; **false**: not included. This parameter is mandatory when **guard_switch** is set to **true**.
  referer_white_list
    string    Whether it is a referer whitelist. **true**: whitelist; **false**: blacklist. This parameter is mandatory when **guard_switch** is set to **true**.
  referer_auth_list.[N]
    array<string>    Domain name list. Each domain name is a regular expression. A maximum of 100 domain names can be included and separated by semicolons (;). This parameter is mandatory when **guard_switch** is set to **true**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": "play.example.com",
  "guard_switch": "true",
  "referer_auth_list": [
    "^http://test.*com$",
    "abc.com"
  ],
  "referer_config_empty": "true",
  "referer_white_list": "false"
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
