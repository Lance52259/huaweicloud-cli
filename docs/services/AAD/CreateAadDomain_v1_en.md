# CreateAadDomain

Creating Domain

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aad/external/domains`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_name
    required    string    body    domain name
  --enterprise_project_id
    required    string    body    enterprise project id
  --real_server
    required    string    body    real server
  --real_server_type
    required    integer    body    real server type. 0 - real server ip, 1 - real server domain name.
  --vips.[N]
    required    array<string>    body    the ip list of AAD instances
  --port_http.[N]
    optional    array<integer>    body    HTTP ports
  --port_https.[N]
    optional    array<integer>    body    HTTPS ports
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD CreateAadDomain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD CreateAadDomain/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_name": "example.com",
    "enterprise_project_id": 0,
    "port_http": [
      {}
    ],
    "port_https": [
      {}
    ],
    "real_server": "1.1.1.1",
    "real_server_type": 0,
    "vips": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD CreateAadDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cname
    string    domain cname
  domainId
    string    domain id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cname": "29xxxxxxxxxxxx1e.huaweisafedns.cn",
  "domainId": "81c8xxxxxxxxxxxxxxxx11c9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
