# ListDataArtsStudioInstances

This API is used to obtain the list of instances.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records on each page. The default value is **20**.
  --offset
    optional    integer    query    Pagination offset. The default value is **0**.
```

## Examples

```bash
hcloud DataArtsStudio ListDataArtsStudioInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  billing_check
    boolean    Whether a bill is required
  count
    integer    Number of returned records
  commodity_orders.[N].project_id
    string    ID of the project to which the instance belongs
  commodity_orders.[N].order_id
    string    Order ID
  commodity_orders.[N].region_id
    string    ID of the current region
  commodity_orders.[N].resource_id
    string    Instance ID
  commodity_orders.[N].resource_name
    string    Instance name
  commodity_orders.[N].subscription_id
    string    Subscription ID
  commodity_orders.[N].resource_type
    string    Resource type. The value is **hws.resource.type.dayu**.
  commodity_orders.[N].resource_spec_code
    string    Product specifications code, such as **dayu.starter**, **dayu.basic**, and **dayu.advanced**.
  commodity_orders.[N].product_id
    string    Product ID. This parameter is not required if CBC is unavailable.
  commodity_orders.[N].order_type
    string    Order type
  commodity_orders.[N].charge_type
    string    Payment type. Leave it blank.
  commodity_orders.[N].is_auto_renew
    integer    Whether auto renewal is enabled. This parameter is mandatory for pay-per-use instances. Value **0** indicates that auto renewal is disabled, and value **1** indicates the opposite.
  commodity_orders.[N].status
    integer    Instance status. Optional values include: **1**: not effective; **2**: effective; **3**: unsubscribed and deleted; **4**: frozen in the retention period; **5**: in the grace period; **6**: deleting
  commodity_orders.[N].vpc_id
    string    VPC ID
  commodity_orders.[N].security_group_id
    string    Security group ID
  commodity_orders.[N].eps_id
    string    Enterprise project ID. This parameter is mandatory if enterprise project is enabled
  commodity_orders.[N].effective_time
    number    Effective time. This parameter is available for yearly/monthly instances only.
  commodity_orders.[N].expire_days
    string    Expiry days. This parameter is available for yearly/monthly instances.
  commodity_orders.[N].expire_time
    number    Expiry date. This parameter is available for yearly/monthly instances.
  commodity_orders.[N].lock_check_endpoint
    string    Lock check endpoint
  commodity_orders.[N].create_user
    string    Creator
  commodity_orders.[N].create_time
    number    Creation time
  commodity_orders.[N].domain_id
    string    Domain ID
  commodity_orders.[N].is_trial_order
    integer    Whether the order is a trial order
  commodity_orders.[N].work_space_mode
    string    Workspace mode
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "billing_check": true,
  "commodity_orders": [
    {
      "availability_zone": "cn-north-7b",
      "create_date": 1578469080295,
      "create_user": "ei_dlf_l00341563",
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "effective_time": 1578469113000,
      "eps_id": "0",
      "expire_days": "1015",
      "expire_time": 1686239999000,
      "is_auto_renew": 1,
      "is_trial_order": 0,
      "net_id": "2fe7cc80-5fa8-4a29-9b2e-9c6962cdda29",
      "order_id": "CS2006221939HG86T",
      "order_type": "PERIOD",
      "product_id": "00301-496008-0--0",
      "project_id": "62099355b894428e8916573ae635f1f9",
      "region_id": "cn-north-7",
      "resource_id": "117962bba58643d9b1a873e3cb3b2311",
      "resource_name": "DAYU-default",
      "resource_spec_code": "dayu.advanced",
      "resource_type": "hws.resource.type.dayu",
      "security_group_id": "560a3642-ddb1-4e93-a4bb-e484ae975127",
      "status": 2,
      "subscription_id": "01154-95000037-0",
      "vpc_id": "f35aee01-c4a3-47c1-8d92-9df430537de4",
      "work_space_mode": "PRIVATE"
    }
  ],
  "count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
