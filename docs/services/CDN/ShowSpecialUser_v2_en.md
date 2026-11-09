# ShowSpecialUser

This API is used to query the special CDN configurations of a tenant.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/special-user`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CDN ShowSpecialUser/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    integer    **Definition**
    Whether a tenant can query the total request duration.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query the total request duration.
    - **0**: The tenant cannot query the total request duration.
    **Default Value**
    N/A
  metric
    integer    **Definition**
    Conversion base.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  flux_metric
    integer    **Definition**
    Traffic conversion base.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  cy
    integer    **Definition**
    Whether the country/region statistics interface is enabled for the tenant.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can view country/region statistics interface.
    - **0**: The tenant cannot view country/region statistics interface.
    **Default Value**
    N/A
  h6
    integer    **Definition**
    Whether a tenant can query IPv6 traffic and HTTPS traffic.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query IPv6 traffic and HTTPS traffic.
    - **0**: The tenant cannot query IPv6 traffic and HTTPS traffic.
    **Default Value**
    N/A
  c
    integer    **Definition**
    Whether a tenant can query details about a specific status code.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query details about a specific status code.
    - **0**: The tenant cannot query details about a specific status code.
    **Default Value**
    N/A
  sc
    integer    **Definition**
    Whether HTTP status codes are returned when top URLs are queried.
    **Constraints**
    N/A
    **Range**
    - **1**: HTTP status codes are returned when the tenant queries top URLs.
    - **0**: HTTP status codes are not returned when the tenant queries top URLs.
    **Default Value**
    N/A
  bhc
    integer    **Definition**
    Whether a tenant can query origin status codes.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query origin status codes.
    - **0**: The tenant cannot query origin status codes.
    **Default Value**
    N/A
  pi
    integer    **Definition**
    Whether a tenant can query statistics broken down by protocol and IP version.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query statistics broken down by protocol and IP version.
    - **0**: The tenant cannot query statistics broken down by protocol and IP version.
    **Default Value**
    N/A
  exp5
    integer    **Definition**
    Whether a tenant can export 5-minute granularity data on the tenant portal.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can export 5-minute granularity data on the tenant portal.
    - **0**: The tenant cannot export 5-minute granularity data on the tenant portal.
    **Default Value**
    N/A
  m1
    integer    **Definition**
    Whether a tenant can query 1-minute granularity data on the tenant portal.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query 1-minute granularity data on the tenant portal.
    - **0**: The tenant cannot query 1-minute granularity data on the tenant portal.
    **Default Value**
    N/A
  is_month_m5
    integer    **Definition**
    Whether a tenant can query 5-minute granularity statistics for one month.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can query 5-minute granularity statistics for one month.
    - **0**: The tenant cannot query 5-minute granularity statistics for one month.
    **Default Value**
    N/A
  exp_agy
    integer    **Definition**
    Whether a tenant can specify the availability scope of download links on the tenant portal.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can specify the availability scope of download links on the tenant portal.
    - **0**: The tenant cannot specify the availability scope of download links on the tenant portal.
    **Default Value**
    N/A
  ces_report_site
    integer    **Definition**
    Whether a tenant can report data to Cloud Eye on the International website.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant can report data to Cloud Eye on the International website.
    - **0**: The tenant cannot report data to Cloud Eye on the International website.
    **Default Value**
    N/A
  float
    integer    **Definition**
    Whether the tenant's data is displayed with an applied upward floating coefficient.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant's data is displayed with an applied upward floating coefficient.
    - **0**: The tenant's data is not displayed with an applied upward floating coefficient.
    **Default Value**
    N/A
  is_show_up_bw
    integer    **Definition**
    Whether a tenant is allowed to query the network inbound bandwidth.
    **Constraints**
    N/A
    **Range**
    - **1**: The tenant is allowed to query the network inbound bandwidth.
    - **0**: The tenant is not allowed to query the network inbound bandwidth.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bhc": 0,
  "c": 0,
  "ces_report_site": 0,
  "cy": 0,
  "exp5": 1,
  "exp_agy": 0,
  "float": 0,
  "flux_metric": 1024,
  "h6": 0,
  "is_month_m5": 1,
  "is_show_up_bw": 1,
  "m1": 1,
  "metric": 1000,
  "pi": 0,
  "sc": 0,
  "status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
