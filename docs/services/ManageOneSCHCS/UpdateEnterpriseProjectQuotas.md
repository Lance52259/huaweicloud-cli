# UpdateEnterpriseProjectQuotas

修改配额单元配额。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects/{enterprise_project_id}/quotas"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}/quotas`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    required    string    path    配额单元 ID。
  --services.[N].quotas.[N].az_id
    required    string    body    可用分区 ID。
  --services.[N].quotas.[N].cloud_infra_id
    required    string    body    资源池 ID。
  --services.[N].quotas.[N].parent_id
    required    string    body    父配额资源 ID。
  --services.[N].quotas.[N].quota_limit
    required    integer    body    配额。
  --services.[N].quotas.[N].region_id
    required    string    body    地域 ID。
  --services.[N].quotas.[N].resource_id
    required    string    body    资源 ID。
  --services.[N].service_id
    required    string    body    服务 ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateEnterpriseProjectQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProjectQuotas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "services": [
      {
        "quotas": [
          {
            "az_id": "value",
            "cloud_infra_id": "value",
            "parent_id": "value",
            "quota_limit": 1,
            "region_id": "value",
            "resource_id": "value"
          }
        ],
        "service_id": "value"
      }
    ]
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProjectQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
