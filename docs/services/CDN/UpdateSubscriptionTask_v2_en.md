# UpdateSubscriptionTask

This API is used to modify an operations report subscription task.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1/cdn/statistics/subscription-tasks/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    - Separate multiple domain names with commas (,).
    - Set this parameter to **all** to cover the operations reports for all domain names under the account.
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

1. Run `hcloud CDN UpdateSubscriptionTask/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateSubscriptionTask/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domain_name": "value",
    "emails": "value",
    "name": "value",
    "period_type": 1,
    "report_type": "value"
  },
  "path": {
    "id": 1
  }
}
```

```bash
hcloud CDN UpdateSubscriptionTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
