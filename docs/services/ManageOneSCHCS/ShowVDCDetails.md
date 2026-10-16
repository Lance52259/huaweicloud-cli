# ShowVDCDetails

根据VDC id查询其详情，包含配额详情。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/details"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|300次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/details`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowVDCDetails --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vdc": {
    "cloud_federation_rate": {},
    "cloud_federation_status": false,
    "create_at": 1686512243000,
    "create_user_id": "dbb178f5193b44149fe0451284865e28",
    "create_user_name": "xxx",
    "description": "",
    "domain_id": "7637e739bd734729b31408120a3c21ea",
    "domain_name": "xxx",
    "ecs_used": 0,
    "enabled": true,
    "enterprise_id": null,
    "enterprise_project_id": null,
    "evs_used": 0,
    "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
    "id": "56ed1faf-1d8a-47c2-929e-75c499cdb84f",
    "ldap_id": null,
    "level": 2,
    "mfa_status": "false",
    "name": "xxx",
    "process_id": null,
    "project_count": 0,
    "regions": [
      {
        "action": null,
        "cloud_infras": [
          {
            "available_zones": [
              {
                "az_id": "xxx",
                "cloud_infra_id": "FUSION_CLOUD_cn-global-xxx",
                "extend_param": "{\"cloud_location\":\"localcloud\"}",
                "name": "xxx",
                "quotas": [
                  {
                    "action": null,
                    "resources": [
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "cores"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "ram"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "npu_instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "gpu_instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "vgpu_instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "instance_snapshot"
                      }
                    ],
                    "service_id": "ecs"
                  },
                  {
                    "action": null,
                    "resources": [
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "gigabytes"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "volumes"
                      }
                    ],
                    "service_id": "evs"
                  }
                ],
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
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "vpc"
                  },
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "publicIp"
                  },
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "firewall"
                  }
                ],
                "service_id": "vpc"
              },
              {
                "action": null,
                "resources": [
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "image"
                  }
                ],
                "service_id": "ims"
              },
              {
                "action": null,
                "resources": [
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "instances"
                  }
                ],
                "service_id": "hw_krds"
              }
            ],
            "status": "normal",
            "type": "FUSION_CLOUD"
          }
        ],
        "name": "{\"zh_cn\":\"xxx\",\"en_us\":\"xxx\"}",
        "region_id": "xxx",
        "status": null,
        "type": "private_cloud"
      }
    ],
    "tag": "vdc",
    "third_type": null,
    "top_vdc_id": "bc7384f9-472f-49f2-8260-a7846b5e6e65",
    "upper_vdc_id": "bc7384f9-472f-49f2-8260-a7846b5e6e65",
    "upper_vdc_name": null,
    "utc_create_at": null
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
