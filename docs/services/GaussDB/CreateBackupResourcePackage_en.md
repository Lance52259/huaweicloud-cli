# CreateBackupResourcePackage

This API is used to purchase a yearly/monthly backup resource package.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backups/resource-package`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --charge_info.period_num
    required    integer    body    **Definition**
    
    Subscription period.
    
    **Constraints**
    
    The value must correspond to the subscription period allowed by **period_type**.
    
    **Range**
    
    - When **period_type** is set to **month**, the value range is 1 to 9.
    - When **period_type** is set to **year**, the value range is 1 to 3.
    
    **Default Value**
    
    N/A
  --charge_info.period_type
    required    string    body    **Definition**
    
    Subscription type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **month**: monthly subscriptions
    - **year**: yearly subscriptions
    
    **Default Value**
    
    N/A
  --num
    required    integer    body    **Definition**
    
    Number of backup resource packages.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1–10
    
    **Default Value**
    
    N/A
  --spec_code
    required    string    body    **Definition**
    
    Backup resource package specification code.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    To obtain this value, see [Querying Backup Resource Package Specifications](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowBackupResourcePackageFlavors.html).
    
    **Default Value**
    
    N/A
  --charge_info.is_auto_pay
    optional    boolean    body    **Definition**
    
    Whether the order will be automatically paid. This parameter does not affect the payment method of automatic renewal.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: The order will be automatically paid.
    - **false**: The order will be manually paid.
    
    **Default Value**
    
    false
  --charge_info.is_auto_renew
    optional    boolean    body    **Definition**
    
    Whether automatic renewal is enabled. The renewal period is the same as the original period, and the order will be automatically paid.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: Subscriptions will be automatically renewed.
    - **false**: Subscriptions will not be automatically renewed.
    
    **Default Value**
    
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateBackupResourcePackage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateBackupResourcePackage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charge_info": {
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "month"
    },
    "num": 0,
    "spec_code": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CreateBackupResourcePackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    **Definition**
    
    ID of the order for creating the backup resource package.
    
    **Range**
    
    N/A
  spec_code
    string    **Definition**
    
    Backup resource package specification code.
    
    **Range**
    
    N/A
  num
    integer    **Definition**
    
    Number of backup resource packages.
    
    **Range**
    
    1–10
  period_type
    string    **Definition**
    
    Subscription type.
    
    **Range**
    
    - **month**: monthly subscriptions
    - **year**: yearly subscriptions
  period_num
    integer    **Definition**
    
    Subscription period.
    
    **Range**
    
    - When **period_type** is set to **month**, the value range is 1 to 9.
    - When **period_type** is set to **year**, the value range is 1 to 3.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
