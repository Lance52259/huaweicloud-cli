# ReportExecutedSubscriptionsResult

云服务通知订购实施结果。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X PUT -d'{"status": "successed","instances": [{"instance_id": "dddd","instance_name": "name","instance_type": "ecs","cloud_infra_id": "6666","region_id": "dd","za_id": "za1","project_id": "ddddad","product_id": "ddddad","extend_params": "","result": "successed","error_code": "dddd","zh_message": "ZhongWenXinXi","en_message": "YinWenXinXi","message": "{\"zh_CN\":\"Chinese message\",\"en_US\":\"English message\"}","expired_time": "0"}],"resourceTags": [{"key": "tag_ecs","value": "value_ecs","region_id": "cn_global_2","project_id": "ddddad","resource_id": "ecs","resource_name": "弹性云服务器","resource_type": "ecs","cloud_infra_id": "cloud_infra_1","operation_type": "apply","operate_time": "2019100415243548"}],"quotas": {"project_id": "ddddad","user_id": "ddddad","region_id": "ddddad","usages": [{"cloud_infra_id": "ddddad","available_zone": "ddddad","service_id": "ddddad","resources": [{"resource": "ddddad","used": "10.0","target_id": "ddddad"}]}]},"extend_quotas": [{"project_id": "ddddad","user_id": "ddddad","region_id": "cn-global_1","usages": [{"cloud_infra_id": "ddddad","available_zone": "az-1","service_id": "ecs","resources": [{"resource": "ecs_1","used": "20.0","target_id": "ddddad"}]}]}]}' https://accessip:port/rest/subscription/v3.0/subscriptions/5555ewe5qewrqer5/result
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/subscription/v3.0/subscriptions/{{subscription_id}}/result`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --subscription_id
    required    string    path    订单号，最大长度36。
  --instances.[N].project_id
    required    string    body    资源空间ID,最大长度36。
  --instances.[N].region_id
    required    string    body    Region ID,最大长度36。
  --instances.[N].result
    required    string    body    实例实施结果(successed：成功，failed：失败,partialSuccessed:部分成功)。
  --is_last
    required    boolean    body    最终通知标识符,是：true，不是：false
  --resourceTags.[N].key
    required    string    body    标签的键，最大长度36字符，由英文字母、数字、下划线、中划线、中文字符组成，不能以双下划线开头。
  --status
    required    string    body    实施结果:partialSuccessed,failed,successed,closed。
  --extend_quotas.[N].enterprise_project_id
    optional    string    body    企业项目ID，长度在1-128位之间的数字字母。
  --extend_quotas.[N].project_id
    optional    string    body    资源空间ID，长度在1-128位之间的数字字母。
  --extend_quotas.[N].usages.[N].available_zone
    optional    string    body    可用分区ID，长度在0-128之间。
  --extend_quotas.[N].usages.[N].cloud_infra_id
    optional    string    body    资源池ID，长度在0-128之间。
  --extend_quotas.[N].usages.[N].region_id
    optional    string    body    区域ID，长度在0-128之间。
  --extend_quotas.[N].usages.[N].resources.[N].reserved
    optional    number    body    预扣配额，取值在-2147483647-2147483647之间。
  --extend_quotas.[N].usages.[N].resources.[N].resource
    optional    string    body    资源ID，长度在1-255之间。
  --extend_quotas.[N].usages.[N].resources.[N].used
    optional    number    body    使用配额，取值在-2147483647-2147483647之间。
  --extend_quotas.[N].usages.[N].service_id
    optional    string    body    配额服务ID，长度在1-255之间。
  --extend_quotas.[N].user_id
    optional    string    body    用户ID，长度在0-36位之间的数字字母。
  --instances.[N].az_id
    optional    string    body    AZ ID,最大长度128。
  --instances.[N].cloud_infra_id
    optional    string    body    资源池ID，最大长度64。
  --instances.[N].en_message
    optional    string    body    英文错误信息,最大长度2048。
  --instances.[N].error_code
    optional    string    body    错误码,最大长度36。
  --instances.[N].expired_time
    optional    string    body    到期时间,0表示无限期。格式：yyyy-MM-dd HH:59:59。
  --instances.[N].extend_params
    optional    string    body    附件参数信息，json格式，最大长度512。
  --instances.[N].instance_id
    optional    string    body    实例id,最大长度64。
  --instances.[N].instance_name
    optional    string    body    实例名称,最大长度256。
  --instances.[N].instance_type
    optional    string    body    实例类型,如ECS、EVS；最大长度32。
  --instances.[N].message
    optional    string    body    错误信息,最大长度4096。格式："zh_CN":"中文信息","en_US":"英文信息"。
  --instances.[N].product_id
    optional    string    body    产品id,最大长度36。
  --instances.[N].zh_message
    optional    string    body    中文错误信息,最大长度2048。
  --quotas.enterprise_project_id
    optional    string    body    企业项目ID，长度在1-128位之间的数字字母。
  --quotas.project_id
    optional    string    body    资源空间ID，长度在1-128位之间的数字字母。
  --quotas.usages.[N].available_zone
    optional    string    body    可用分区ID，长度在0-128之间。
  --quotas.usages.[N].cloud_infra_id
    optional    string    body    资源池ID，长度在0-128之间。
  --quotas.usages.[N].region_id
    optional    string    body    区域ID，长度在0-128之间。
  --quotas.usages.[N].resources.[N].reserved
    optional    number    body    预扣配额，取值在-2147483647-2147483647之间。
  --quotas.usages.[N].resources.[N].resource
    optional    string    body    资源ID，长度在1-255之间。
  --quotas.usages.[N].resources.[N].used
    optional    number    body    使用配额，取值在-2147483647-2147483647之间。
  --quotas.usages.[N].service_id
    optional    string    body    配额服务ID，长度在1-255之间。
  --quotas.user_id
    optional    string    body    用户ID，长度在0-36位之间的数字字母。
  --resourceTags.[N].id
    optional    string    body    标签ID，保留字段，当前暂无实际作用。
  --resourceTags.[N].value
    optional    string    body    标签的值，最大长度43字符，由英文字母、数字、下划线、点、中划线、中文字符组成，创建时必填。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ReportExecutedSubscriptionsResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ReportExecutedSubscriptionsResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
