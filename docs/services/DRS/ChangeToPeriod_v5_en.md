# ChangeToPeriod

This API is used to change the billing mode of a real-time synchronization or DR task from pay-per-use to yearly/monthly.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/job/{{job_id}}/change-to-period`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    ID of the task for changing the billing mode to yearly/monthly.
  --is_auto_pay
    required    boolean    body    Whether to enable automatic payment.
  --is_auto_renew
    required    boolean    body    Whether to enable automatic renewal.
  --period_num
    required    integer    body    Number of subscription periods.
  --period_type
    required    string    body    Order type. The values are as follows:
    - **2**: monthly
    - **3**: yearly
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ChangeToPeriod/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ChangeToPeriod/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ChangeToPeriod/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2405300934ADBGS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CMM.1009",
  "error_msg": "Parameter for Provisioning."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
