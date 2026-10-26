# ListBotMTopnRequest

Query topn bot requests in BotM

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/overviews/bot-manager/topn-bot-request`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    query    End time
  --start_time
    required    integer    query    Start time
  --enterprise_project_id
    optional    string    query    Enterprise project ID
  --hosts
    optional    array<string>    query    Domain name
  --region
    optional    string    query    Region
  --site
    optional    string    query    Site
  --tenant_id
    optional    string    query    Tenant ID
  --topn
    optional    integer    query    Value of n
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListBotMTopnRequest --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListBotMTopnRequest --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "hosts": [
      "value1"
    ],
    "region": "value",
    "site": "value",
    "start_time": 1,
    "tenant_id": "value",
    "topn": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListBotMTopnRequest --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topn_known_bots.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topn_known_bots.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  topn_domains.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topn_domains.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  topn_src_ips.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topn_src_ips.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  topn_src_ip_asns.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topn_src_ip_asns.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  topn_src_ip_geolocations.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topn_src_ip_geolocations.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  topn_ja4_fps.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topn_ja4_fps.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topn_domains": [],
  "topn_ja3_fps": [],
  "topn_ja4_fps": [],
  "topn_known_bots": [],
  "topn_src_ip_asns": [],
  "topn_src_ip_geolocations": [],
  "topn_src_ips": []
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
