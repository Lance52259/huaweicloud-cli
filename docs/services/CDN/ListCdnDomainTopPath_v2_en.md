# ListCdnDomainTopPath

This API is used to query the access details of the top 100 paths.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/top-path`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    query    **Definition**
    Domain name list.
    > If no data is available for a domain name within the query period, no information about the domain name is returned.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    - **all** indicates that all domain names are queried.
    - Use commas (,) to separate multiple domain names, for example, **www.test1.com,www.test2.com**.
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
    - Metric type.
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

1. Run `hcloud CDN ListCdnDomainTopPath/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListCdnDomainTopPath/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value",
    "user_domain_id": "value"
  }
}
```

```bash
hcloud CDN ListCdnDomainTopPath/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
