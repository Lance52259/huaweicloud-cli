# UpdateVdcQuota

修改vdc配额，最大支持修改1000个配额项

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.3/vdcs/{vdc_id}/quotas"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|2500ms|
|TP99.9请求时延|5000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.3/vdcs/{{vdc_id}}/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID。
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

1. 执行 `hcloud ManageOneSCHCS UpdateVdcQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateVdcQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateVdcQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "xxx",
  "quota_change_id": "xxx"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
