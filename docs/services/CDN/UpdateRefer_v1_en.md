# UpdateRefer

This API is used to configure a referer list. Users are identified and filtered based on the list, so access sources can be controlled.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/referer`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --referer.referer_type
    required    integer    body    Specifies the type of the referer filtering rule. Possible values: **0** (no referer filtering), **1** (blacklist), and **2** (whitelist). Default value: **0**.
  --referer.include_empty
    optional    boolean    body    Specifies whether a blank referer is included in the blacklist or whitelist. If you configure a referer blacklist and enable this function, requests with no referers are not allowed. If you configure a referer whitelist and enable this function, requests with no referers are allowed. Default value: **false**.
  --referer.referer_list
    optional    string    body    Specifies the referer validation configuration. Multiple IP addresses or domain names are supported and they must be separated by semicolons (;). This parameter is mandatory when referer validation is enabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateRefer/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateRefer/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "referer": {
      "include_empty": true,
      "referer_list": "string",
      "referer_type": 0
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateRefer/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  referer.referer_type
    integer    Specifies the type of the referer filtering rule. Possible values: **0** (no referer filtering), **1** (blacklist), and **2** (whitelist). Default value: **0**.
  referer.referer_list
    string    Specifies the referer validation configuration. Multiple IP addresses or domain names are supported and they must be separated by semicolons (;). This parameter is mandatory when referer validation is enabled.
  referer.include_empty
    boolean    Specifies whether a blank referer is included in the blacklist or whitelist. If you configure a referer blacklist and enable this function, requests with no referers are not allowed. If you configure a referer whitelist and enable this function, requests with no referers are allowed. By default, blank referers are not included.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "referer": {
    "include_empty": false,
    "referer_list": "www.example1.com;www.example2.com",
    "referer_type": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
