# ListPackage

Querying Package List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/cnad/packages`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud AAD ListPackage/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    The number of packages
  items.[N].package_id
    string    package id
  items.[N].package_name
    string    package name
  items.[N].region_id
    string    region id
  items.[N].protection_type
    integer    protection type
  items.[N].instance_type
    string    package type
  items.[N].resource_id
    string    resource id
  items.[N].count_down_code
    string    countdown code
  items.[N].count_down_infos
    string    countdown infos
  items.[N].count_down_tips
    string    countdown tips
  items.[N].order_id
    string    order id
  items.[N].subscription_id
    string    subscription id
  items.[N].ip_num
    integer    ip numbers
  items.[N].ip_num_now
    integer    ip numbers for now
  items.[N].protection_num_now
    integer    protection numbers for now
  items.[N].protection_num
    integer    protection numbers,9999 means unlimited
  items.[N].basic_bandwidth
    integer    basic bandwidth
  items.[N].elastic_bandwidth
    integer    elastic bandwidth
  items.[N].service_bandwidth
    integer    service bandwidth
  items.[N].clean_bandwidth
    integer    clean bandwidth
  items.[N].policy_num
    integer    policy numbers
  items.[N].is_old
    boolean    Whether it is an old protection package (Old protection packages do not support upgrade specifications), default false
  items.[N].new_flag
    boolean    CNAD Pro and CNAD ep editions purchased after the merger are marked true
  items.[N].create_time
    integer    create time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "basic_bandwidth": 10,
      "clean_bandwidth": 100,
      "count_down_code": "hws_countdown_period_using",
      "count_down_infos": "{\"status\":2,\"nextOperationPolicy\":0,\"nextOperationRemainingDay\":10}",
      "count_down_tips": "{\"effTime\": '2022-10-09T10:00:17Z', \"expTime\": '2022-12-09T15:59:59Z'}",
      "create_time": 1665309611045,
      "elastic_bandwidth": 200,
      "instance_type": "cnad_pro",
      "ip_num": 100,
      "ip_num_now": 100,
      "is_old": false,
      "new_flag": true,
      "order_id": "CS2211020327RKFEA",
      "package_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
      "package_name": "name",
      "policy_num": 1,
      "protection_num": 9999,
      "protection_num_now": 1,
      "protection_type": 0,
      "region_id": "cn-north4",
      "resource_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
      "service_bandwidth": 100,
      "subscription_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
