# UpdateSubscriptionTask

This API is used to modify an operations report subscription task.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1/cdn/statistics/subscription-tasks/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    integer    path    **Definition**
    Subscription task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --domain_name
    optional    string    body    **Definition**
    List of subscribed domain names.
    > Multiple domain names are allowed.
    
    **Constraints**
    N/A
    **Range**
    - Multiple domain names must be separated with commas (,).
    - If this parameter is set to **all**, operations reports are subscribed for all domain names under the account.
    
    **Default Value**
    N/A
  --emails
    optional    string    body    **Definition**
    Email addresses for receiving operations reports.
    > Multiple email addresses are allowed.
    
    **Constraints**
    N/A
    **Range**
    Separate multiple email addresses with commas (,).
    **Default Value**
    N/A
  --name
    optional    string    body    **Definition**
    Subscription task name.
    **Constraints**
    The value can contain a maximum of 32 characters.
    **Range**
    Letters and hyphens (-) are supported.
    **Default Value**
    N/A
  --period_type
    optional    integer    body    **Definition**
    Subscription task type.
    **Constraints**
    N/A
    **Range**
    - **0**: daily report
    - **1**: weekly report
    - **2**: monthly report
    
    **Default Value**
    N/A
  --report_type
    optional    string    body    **Definition**
    Operations report type.
    > Multiple report types are allowed.
    
    **Constraints**
    N/A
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
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateSubscriptionTask/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateSubscriptionTask/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_name": "doupic.com,cdn-1.com,statistics-design-1.com,statistics-design-2.com",
    "emails": "user1@email.com,user2@email.com",
    "name": "CDN-Daily-Report",
    "period_type": 0,
    "report_type": "0,1,2,3,4,5"
  },
  "path": {
    "id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateSubscriptionTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
