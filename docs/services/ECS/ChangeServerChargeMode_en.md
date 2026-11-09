# ChangeServerChargeMode

This API is used to change the ECS billing mode.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/actions/change-charge-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_mode
    required    string    body    Specifies the new billing mode.prePaid: Change the billing mode to yearly/monthly.
  --server_ids.[N]
    required    array<string>    body    Specifies the IDs of ECSs whose billing modes are to be changed from pay-per-use to yearly/monthly.
  --dry_run
    optional    boolean    body    Specifies whether to check the request and change the billing mode.
    true: The system sends a check request and does not change the billing mode. Check items include mandatory parameters and request format.If the check fails, the system returns an error.If the check is successful, the system returns status code 202.
    false: The system sends a normal request. After the check is passed, the system changes the ECS billing mode.
    The default value is false
  --prepaid_options.auto_pay
    optional    boolean    body    Specifies whether to enable automatic payment.
    Value options:
    true: Automatic payment is enabled. Ensure that the account balance is sufficient, or abnormal orders are generated and the original orders are discarded.
    false: Orders are generated and no fees are deducted.
    The default value is false.
  --prepaid_options.auto_renew
    optional    boolean    body    Specifies whether to enable auto-renewal.
    Value options:
    true: Auto-renewal is enabled.
    false: Auto-renewal is disabled.
    The default value is false.
  --prepaid_options.include_data_disks
    optional    boolean    body    Specifies whether to change the billing modes of all pay-per-use data disks to yearly/monthly.
    If this parameter is true, the billing modes of non-shared pay-per-use disks are changed to yearly/monthly.
    The billing modes of ECSs that have shared EVS disks, DSS disks, or DESS disks attached cannot be changed.
    The default value is false.
  --prepaid_options.include_publicips
    optional    boolean    body    Specifies whether to change the billing modes of EIPs that are exclusive or billed by bandwidth to yearly/monthly.
    After the EIPs are changed to yearly/monthly, they can be unbound or deleted separately.
    The default value is false.
  --prepaid_options.period_num
    optional    string    body    Specifies the number of subscription periods.
    Value range:
    When period_type is set to month, the value range is from 1 to 9.
    When period_type is set to year, the value range is from 1 to 3.
  --prepaid_options.period_type
    optional    string    body    Specifies the subscription period.
    Value options:
    month: indicates that the subscription period is month.
    year: indicates that the subscription period is year.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ChangeServerChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ChangeServerChargeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charge_mode": "prePaid",
    "dry_run": false,
    "prepaid_options": {
      "auto_pay": false,
      "auto_renew": false,
      "include_data_disks": false,
      "include_publicips": false,
      "period_num": "1",
      "period_type": "month"
    },
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ChangeServerChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Specifies the ID of an order.
  job_id
    string    Specifies the task ID returned after a task is submitted. The task ID can be used to query the task execution status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2209141549862WI"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
