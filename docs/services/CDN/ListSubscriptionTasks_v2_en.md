# ListSubscriptionTasks

This API is used to query operations report subscription tasks by page.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1/cdn/statistics/subscription-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    0�C100
    **Default Value**
    5
    > If this parameter is left empty or set to **0**, the default value is used.
  --offset
    optional    integer    query    **Definition**
    Offset.
    > It indicates the point from which the query starts.
    
    **Constraints**
    N/A
    **Range**
    The offset must be greater than or equal to 0.
    **Default Value**
    0
```

## Examples

```bash
hcloud CDN ListSubscriptionTasks/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of subscription tasks.
    **Range**
    N/A
  data.[N].id
    integer    **Definition**
    Subscription task ID.
    **Range**
    N/A
  data.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  data.[N].update_time
    integer    **Definition**
    Last update time.
    **Range**
    N/A
  data.[N].name
    string    **Definition**
    Subscription task name.
    **Constraints**
    The value can contain a maximum of 32 characters.
    **Range**
    Letters and hyphens (-) are supported.
  data.[N].period_type
    integer    **Definition**
    Subscription task type.
    **Range**
    - **0**: daily report
    - **1**: weekly report
    - **2**: monthly report
  data.[N].emails
    string    **Definition**
    Email addresses for receiving operations reports.
    > Multiple email addresses are allowed.
    
    **Range**
    Separate multiple email addresses with commas (,).
  data.[N].domain_name
    string    **Definition**
    List of subscribed domain names.
    > Multiple domain names are allowed.
    
    **Range**
    - Separate multiple domain names with commas (,).
    - Set this parameter to **all** to cover the operations reports for all domain names under the account.
  data.[N].report_type
    string    **Definition**
    Operations report type.
    > Multiple report types are allowed.
    
    **Range**
    - Separate multiple report types with commas (,).
    - **0**: access area distribution
    - **1**: country distribution
    - **2**: carrier distribution
    - **3**: domain name rankings (by traffic)
    - **4**: popular URLs (by traffic)
    - **5**: popular URLs (by the number of requests)
    - **6**: popular referers (by traffic)
    - **7**: popular referers (by the number of requests)
    - **10**: popular origin URLs (by traffic)
    - **11**: popular origin URLs (by the number of requests)
    - **13**: popular user agents (by traffic)
    - **14**: popular user agents (by the number of requests)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "create_time": 1675134803874,
      "domain_name": "www.test1.com",
      "emails": "a****@email.com",
      "id": 101,
      "name": "CDN daily report",
      "period_type": 0,
      "report_type": "0",
      "update_time": 1675134803874
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
