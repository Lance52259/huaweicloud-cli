# ListTenantQuota

统计当前VDC下进行中且已设置配额的配额单元详情。
如需要通过配额服务ID查询，建议使用GET /rest/vdc/v3.0/vdcs/{vdc_id}/quotas替代。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.1/vdcs/{vdc_id}/quotas"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --all_quota
    optional    boolean    query    是否返回下级配额标识。
  --region_id
    optional    string    query    地域标识，长度在1-32位，包含数字字母中划线。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListTenantQuota --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "default_value": -1,
  "has_child": true,
  "quotas": {
    "quotas": [
      {
        "all_quotas": null,
        "cloud_federation_rate": null,
        "enterprise_id": null,
        "region_num": 1,
        "regions": [
          {
            "action": null,
            "cloud_infras": [
              {
                "available_zones": [
                  {
                    "az_id": "fsp137.type1",
                    "cloud_infra_id": "FUSION_CLOUD_cn-global-137",
                    "extend_param": "{\"cloud_location\":\"localcloud\"}",
                    "name": "xxxxxx",
                    "quotas": [],
                    "status": "normal",
                    "type": "KVM"
                  }
                ],
                "cloud_infra_id": "FUSION_CLOUD_cn-global-137",
                "name": "OpenStack_cn-global-137",
                "quotas": [
                  {
                    "action": null,
                    "resources": [
                      {
                        "local_limit": 1000001,
                        "local_used": 0,
                        "other_limit": 0,
                        "other_used": 0,
                        "resource": "gigabytes"
                      },
                      {
                        "local_limit": 1112,
                        "local_used": 0,
                        "other_limit": 0,
                        "other_used": 0,
                        "resource": "volumes"
                      }
                    ],
                    "service_id": "evs"
                  }
                ],
                "status": "normal",
                "type": "FUSION_CLOUD"
              }
            ],
            "name": "{\"zh_cn\":\"深圳137环境\",\"en_us\":\"深圳137环境\"}",
            "region_id": "cn-global-137",
            "status": null,
            "type": "private_cloud"
          }
        ],
        "status": false,
        "vdc_id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97"
      }
    ],
    "tenant_num": 1
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
