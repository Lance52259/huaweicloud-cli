# ReportExecutedSubscriptionsResult

Receiving Subscription Implementation Result Notifications from cloud service.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X PUT -d'{"status": "successed","instances": [{"instance_id": "dddd","instance_name": "name","instance_type": "ecs","cloud_infra_id": "6666","region_id": "dd","za_id": "za1","project_id": "ddddad","product_id": "ddddad","extend_params": "","result": "successed","error_code": "dddd","zh_message": "ZhongWenXinXi","en_message": "YinWenXinXi","message": "{\"zh_CN\":\"Chinese message\",\"en_US\":\"English message\"}","expired_time": "0"}],"resourceTags": [{"key": "tag_ecs","value": "value_ecs","region_id": "cn_global_2","project_id": "ddddad","resource_id": "ecs","resource_name": "EVS","resource_type": "ecs","cloud_infra_id": "cloud_infra_1","operation_type": "apply","operate_time": "2019100415243548"}],"quotas": {"project_id": "ddddad","user_id": "ddddad","region_id": "ddddad","usages": [{"cloud_infra_id": "ddddad","available_zone": "ddddad","service_id": "ddddad","resources": [{"resource": "ddddad","used": "10.0","target_id": "ddddad"}]}]},"extend_quotas": [{"project_id": "ddddad","user_id": "ddddad","region_id": "cn-global_1","usages": [{"cloud_infra_id": "ddddad","available_zone": "az-1","service_id": "ecs","resources": [{"resource": "ecs_1","used": "20.0","target_id": "ddddad"}]}]}]}' https://accessip:port/rest/subscription/v3.0/subscriptions/5555ewe5qewrqer5/result
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/subscription/v3.0/subscriptions/{{subscription_id}}/result`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --subscription_id
    required    string    path    Indicates the order ID. The ID can contain a maximum of 36 characters.
  --instances.[N].project_id
    required    string    body    Indicates the resource space ID. The ID can contain a maximum of 36 characters.
  --instances.[N].region_id
    required    string    body    Indicates the region ID. The ID can contain a maximum of 36 characters.
  --instances.[N].result
    required    string    body    Indicates the resource implementation result. The value can be successed, failed, or partialSuccessed.
  --is_last
    required    boolean    body    Indicates the the last once to notice subscription result.The value can be true or false.
  --resourceTags.[N].key
    required    string    body    Indicates the tag key, which can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. The value cannot start with two consecutive underscores (_).
  --status
    required    string    body    Indicates the subscription implementation result. (partialSuccessed,failed,successed,closed)
  --extend_quotas.[N].enterprise_project_id
    optional    string    body    Enterprise Project ID that contains 1 to 128 characters.
  --extend_quotas.[N].project_id
    optional    string    body    Project ID that contains 1 to 128 characters.
  --extend_quotas.[N].usages.[N].available_zone
    optional    string    body    available zone ID that contains 0 to 128 characters.
  --extend_quotas.[N].usages.[N].cloud_infra_id
    optional    string    body    cloud infrastructure ID that contains 0 to 128 characters.
  --extend_quotas.[N].usages.[N].region_id
    optional    string    body    region ID that contains 0 to 128 characters.
  --extend_quotas.[N].usages.[N].resources.[N].reserved
    optional    number    body    reserved quotas.
  --extend_quotas.[N].usages.[N].resources.[N].resource
    optional    string    body    resource ID.
  --extend_quotas.[N].usages.[N].resources.[N].used
    optional    number    body    used quotas.
  --extend_quotas.[N].usages.[N].service_id
    optional    string    body    service ID.
  --extend_quotas.[N].user_id
    optional    string    body    user ID that contains 0 to 36 characters.
  --instances.[N].az_id
    optional    string    body    Indicates the available zone ID. The ID can contain a maximum of 128 characters.
  --instances.[N].cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --instances.[N].en_message
    optional    string    body    Indicates the error information (English). The information can contain a maximum of 2048 characters.
  --instances.[N].error_code
    optional    string    body    Indicates the error code. The code can contain a maximum of 36 characters.
  --instances.[N].expired_time
    optional    string    body    Indicates the validity period. The value can be 0 or a string in time format. Value 0 indicates that the validity period is not limited.for example,yyyy-MM-dd HH:59:59.
  --instances.[N].extend_params
    optional    string    body    Indicates the extend params information in JSON format The params can contain a maximum of 512 characters.
  --instances.[N].instance_id
    optional    string    body    Indicates the instance ID. The ID can contain a maximum of 64 characters.
  --instances.[N].instance_name
    optional    string    body    Indicates the instance name. The name can contain a maximum of 256 characters.
  --instances.[N].instance_type
    optional    string    body    Indicates the instance type, for example, ECS or EVS. The value can contain a maximum of 32 characters.
  --instances.[N].message
    optional    string    body    Indicates the error information. The information can contain a maximum of 4096 characters.for example, {"zh_CN":"Chinese message","en_US":"English message"}.
  --instances.[N].product_id
    optional    string    body    Indicates the product ID. The ID can contain a maximum of 36 characters.
  --instances.[N].zh_message
    optional    string    body    Indicates the error information (Chinese). The information can contain a maximum of 2048 characters.
  --quotas.enterprise_project_id
    optional    string    body    Enterprise Project ID that contains 1 to 128 characters.
  --quotas.project_id
    optional    string    body    Project ID that contains 1 to 128 characters.
  --quotas.usages.[N].available_zone
    optional    string    body    available zone ID that contains 0 to 128 characters.
  --quotas.usages.[N].cloud_infra_id
    optional    string    body    cloud infrastructure ID that contains 0 to 128 characters.
  --quotas.usages.[N].region_id
    optional    string    body    region ID that contains 0 to 128 characters.
  --quotas.usages.[N].resources.[N].reserved
    optional    number    body    reserved quotas.
  --quotas.usages.[N].resources.[N].resource
    optional    string    body    resource ID.
  --quotas.usages.[N].resources.[N].used
    optional    number    body    used quotas.
  --quotas.usages.[N].service_id
    optional    string    body    service ID.
  --quotas.user_id
    optional    string    body    user ID that contains 0 to 36 characters.
  --resourceTags.[N].id
    optional    string    body    Indicates the tag ID. This parameter is reserved and not used at present.
  --resourceTags.[N].value
    optional    string    body    Indicates the tag value, which can contain a maximum of 43 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed. This parameter is mandatory during creation.
```

## Examples

1. Run `hcloud ManageOneSCHCS ReportExecutedSubscriptionsResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ReportExecutedSubscriptionsResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "extend_quotas": [
      {
        "enterprise_project_id": "value",
        "project_id": "value",
        "usages": [
          {
            "available_zone": "value",
            "cloud_infra_id": "value",
            "region_id": "value",
            "resources": [
              {
                "reserved": 1,
                "resource": "value",
                "used": 1
              }
            ],
            "service_id": "value"
          }
        ],
        "user_id": "value"
      }
    ],
    "instances": [
      {
        "az_id": "value",
        "cloud_infra_id": "value",
        "en_message": "value",
        "error_code": "value",
        "expired_time": "value",
        "extend_params": "value",
        "instance_id": "value",
        "instance_name": "value",
        "instance_type": "value",
        "message": "value",
        "product_id": "value",
        "project_id": "value",
        "region_id": "value",
        "result": "value",
        "zh_message": "value"
      }
    ],
    "is_last": true,
    "quotas": {
      "enterprise_project_id": "value",
      "project_id": "value",
      "usages": [
        {
          "available_zone": "value",
          "cloud_infra_id": "value",
          "region_id": "value",
          "resources": [
            {
              "reserved": 1,
              "resource": "value",
              "used": 1
            }
          ],
          "service_id": "value"
        }
      ],
      "user_id": "value"
    },
    "resourceTags": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ],
    "status": "value"
  },
  "path": {
    "subscription_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ReportExecutedSubscriptionsResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
