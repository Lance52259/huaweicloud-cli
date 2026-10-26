# ListVdcQuotas

统计当前VDC下进行中且已设置配额的配额单元详情。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/quotas"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|200次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/quotas`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vdc_id
    required    string    path    VDC的id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --limit
    optional    integer    query    分页查询的起始位置，默认查询全部，取值在1-100之间。
  --need_update_check
    optional    boolean    query    是否获取VDC配额允许设置的最大最小值。
  --region_id
    optional    string    query    地域标识，长度在1-64位。
  --service_id
    optional    string    query    配额服务ID，长度在1-255之间。
  --start
    optional    integer    query    限制每页显示的条目数量，取值在0-2147483647之间，默认从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListVdcQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVdcQuotas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "limit": 1,
    "need_update_check": true,
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListVdcQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "allQuotas": "1",
      "cloudFederationRate": null,
      "enterpriseId": null,
      "regionNum": 1,
      "regions": [
        {
          "action": null,
          "cloudInfras": [
            {
              "availableZones": [
                {
                  "az_id": "azcong.dc0",
                  "extend_param": "{\"cloud_location\":\"localcloud\"}",
                  "name": "azcong.dc0",
                  "quotas": [
                    {
                      "action": null,
                      "resources": [
                        {
                          "local_limit": 20,
                          "local_used": 0,
                          "max": -1,
                          "min": 0,
                          "other_limit": 0,
                          "other_used": 0,
                          "resource": "instances"
                        },
                        {
                          "local_limit": 20,
                          "local_used": 0,
                          "max": -1,
                          "min": 0,
                          "other_limit": 0,
                          "other_used": 0,
                          "resource": "vcpu"
                        }
                      ],
                      "service_id": "ecs"
                    }
                  ],
                  "status": "normal",
                  "type": "KVM"
                }
              ],
              "cloudInfraId": "FUSION_CLOUD_gr-region-cong",
              "clusters": [],
              "name": "OpenStack_gr-region-cong",
              "quotas": [
                {
                  "action": null,
                  "resources": [
                    {
                      "localLimit": -1,
                      "localUsed": 0,
                      "max": -1,
                      "min": 0,
                      "otherLimit": -1,
                      "otherUsed": 0,
                      "resource": "exclusive_app_count"
                    },
                    {
                      "localLimit": -1,
                      "localUsed": 0,
                      "max": -1,
                      "min": 0,
                      "otherLimit": -1,
                      "otherUsed": 0,
                      "resource": "exclusive_cluster_count"
                    }
                  ],
                  "serviceId": "dayu"
                }
              ],
              "status": "normal",
              "type": "FUSION_CLOUD"
            }
          ],
          "name": "{\"zh_cn\":\"GR从region\",\"enUs\":\"GR从region\"}",
          "regionId": "gr-region-cong",
          "status": null,
          "type": "private_cloud"
        }
      ],
      "status": false,
      "vdcId": "fd55cc21-860b-4dff-a0f1-146603e97c1f"
    }
  ],
  "tenantNum": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
