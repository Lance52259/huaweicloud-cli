# ListContainerQuotaHistory

查询VDC或者配额单元配额变更历史。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -X GET "https://{endpoint}/rest/vdc/v3.0/quotas/ee236bef-56f7-4a87-841d-d2db9d8f613d/history"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/quotas/{{container_id}}/history`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --container_id
    required    string    path    VDC ID或者EP ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在1-1000之间。
  --quota_change_id
    optional    string    query    配额变更id。
  --region_id
    optional    string    query    区域id。
  --service_id
    optional    string    query    服务id。
  --start
    optional    integer    query    分页查询的起始位置，默认从0开始， 取值范围在0-2147483647之间。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListContainerQuotaHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListContainerQuotaHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "container_id": "value"
  },
  "query": {
    "limit": 1,
    "quota_change_id": "value",
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListContainerQuotaHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "container_id": "xxxx",
      "create_at": 1685018092249,
      "id": "40c0519a-6a08-4f3e-81b5-ef56e7471ca7",
      "name": "zcy_admin",
      "order_id": "20230523193332342902907",
      "quotas": [
        {
          "az_id": "fsp137.type1",
          "az_name": "深圳137环境计算区",
          "cloud_infra_id": "FUSION_CLOUD_cn-global-137",
          "cloud_infra_name": "OpenStack_cn-global-137",
          "new_quota": 500,
          "old_quota": -1,
          "parent_id": "instances",
          "region_id": "cn-global-137",
          "region_name": "{\"zh_cn\":\"深圳137环境\",\"en_us\":\"深圳137环境\"}",
          "resource_id": "instances",
          "resource_name": "{\"en_us\":\"Instances\",\"zh_cn\":\"实例\"}",
          "service_id": "evs",
          "service_name": "{\"en_us\":\"Elastic Volume Service\",\"zh_cn\":\"弹性云硬盘\"}",
          "unit": "{\"en_us\":\"\",\"zh_cn\":\"台\"}"
        }
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
