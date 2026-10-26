# UpdateTenantUsages

更新资源空间使用量。最大支持修改1000个配额项。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://access{endpoint}/rest/vdc/v3.0/quotas/regions/{region_id}"
``` 

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/quotas/regions/{{region_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --region_id
    required    string    path    地域ID，长度在1-32位，包含数字字母中划线。
  --quotas.project_id
    required    string    body    资源空间ID，长度在1-128位之间的数字字母。
  --quotas.enterprise_project_id
    optional    string    body    企业项目ID，长度在1-128位之间的数字字母。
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateTenantUsages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateTenantUsages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
    }
  },
  "path": {
    "region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateTenantUsages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
