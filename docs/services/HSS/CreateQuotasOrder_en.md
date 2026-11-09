# CreateQuotasOrder

The billing mode can only be yearly/monthly when an order quota is created by HSS.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/quotas/orders`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --period_num
    required    integer    body    **Definition**
    Number of subscription periods.
    **Constraints**
    N/A
    **Range**
    An integer in the range 1 to 1000.
    **Default Value**
    N/A
  --period_type
    required    integer    body    **Definition**
    Subscription period type.
    **Constraints**
    N/A
    **Range**
      - **2**: month
      - **3**: year
    **Default Value**
    N/A
  --resource_spec_code
    required    string    body    **Definition**
    Resource specifications.
    **Constraints**
    N/A
    **Range**
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    **Default Value**
    N/A
  --subscription_num
    required    integer    body    **Definition**
    Subscription quantity.
    **Constraints**
    N/A
    **Range**
    An integer in the range 1 to 500.
    **Default Value**
    N/A
  --is_auto_pay
    optional    boolean    body    **Definition**
    Whether to support automatic payment. The options are **true** (yes) and **false** (no).
    **Constraints**
    N/A
    **Range**
    true/false
    **Default Value**
    false
  --is_auto_renew
    optional    boolean    body    **Definition**
    Whether to support auto renewal. The options are **true** (yes) and **false** (no).
    **Constraints**
    N/A
    **Range**
    true/false
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateQuotasOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateQuotasOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 0,
    "period_type": 0,
    "resource_spec_code": "string",
    "subscription_num": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateQuotasOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    **Definition**
    Order ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2404171642AAAAA"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
