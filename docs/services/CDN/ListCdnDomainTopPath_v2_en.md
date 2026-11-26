# ListCdnDomainTopPath

This API is used to query the access details of the top 100 paths.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/top-path`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    query    **Definition**
    Domain name list.
    > If no data is available for a domain name within the query period, no information about the domain name is returned.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    - **all** indicates that all domain names are queried.
    - Multiple domain names must be separated by commas (,). For example, **www.test1.com,www.test2.com**.
    
    **Default Value**
    N/A
  --end_time
    required    integer    query    **Definition**
    End timestamp of the query.
    **Constraints**
    The parameter must be a timestamp in milliseconds at 00:00:00.
    **Range**
    N/A
    **Default Value**
    N/A
  --start_time
    required    integer    query    **Definition**
    Start timestamp of the query.
    **Constraints**
    The parameter must be a timestamp in milliseconds at 00:00:00.
    **Range**
    N/A
    **Default Value**
    N/A
  --stat_type
    required    string    query    **Definition**
    Metric type.
    **Constraints**
    N/A
    **Range**
    - **flux**: traffic
    - **req_num**: number of requests
    
    **Default Value**
    N/A
  --service_area
    optional    string    query    **Definition**
    Service area.
    **Constraints**
    N/A
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    - **global**: global
    
    **Default Value**
    **global**: global
  --user_domain_id
    optional    string    query    **Definition**
    Domain ID of the account to which the domain name belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ListCdnDomainTopPath/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListCdnDomainTopPath/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "www.test1.com",
    "end_time": 1,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value",
    "user_domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ListCdnDomainTopPath/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  top_path_summary.[N].path
    string    **Definition**
    Top 100 paths.
    **Range**
    N/A
  top_path_summary.[N].value
    integer    **Definition**
    Access times of the top 100 paths.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_path_summary": [
    {
      "path": "statistics-collision-domain.autotest.com/collision",
      "value": 47677117273000
    },
    {
      "path": "test1.statistics-design.com/path1",
      "value": 47677117273000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
