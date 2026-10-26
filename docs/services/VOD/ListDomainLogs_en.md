# ListDomainLogs

Queries CDN logs of a specified VOD domain name in a specified period

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/vod/cdn/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain_name
    required    string    query    Acceleration domain name, for example, www.test1.com.
  --query_date
    required    string    query    Query start time. The format is yyyyMMddHHmmss.
    - The query result is the log data within 24 hours after the start time.
    - You can query data of the past month.
  --page_number
    optional    integer    query    Current page number
  --page_size
    optional    integer    query    Number of logs displayed on each page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListDomainLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListDomainLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain_name": "value",
    "page_number": 1,
    "page_size": 1,
    "query_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListDomainLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of logs
  logs.[N].domain_name
    string    Domain name
  logs.[N].start_time
    string    Start time of the query
  logs.[N].end_time
    string    End time of the query
  logs.[N].name
    string    Log name
  logs.[N].size
    integer    Log size
    
    Unit: byte
  logs.[N].link
    string    Log download link. See [Parameter description] (https://support.huaweicloud.com/usermanual-cdn/en-us_topic_0073337424.html) of logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logs": [
    {
      "domain_name": "1866.cdn-vod.huaweicloud.com",
      "end_time": "2021-12-24 00:00:00",
      "link": "http://cdn-log-user-bj4.obs.cn-north-4.myhuaweicloud.com:80/mainland/20211223/23/2021122323-1866.cdn-vod.huaweicloud.com-cn.gz?AccessKeyId=AOV5GWALBMNTLIYDEQLV\u0026Expires=1641433717\u0026response-content-disposition=attachment%3Bfilename%3D%222021122323-1866.cdn-vod.huaweicloud.com-cn.gz%22\u0026Signature=1wRf15485Ftde423huRbqdBaFhA%3D",
      "name": "2021122323-1866.cdn-vod.huaweicloud.com-cn.gz",
      "size": 225,
      "start_time": "2021-12-23 23:00:00"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
