# ShowVDCTreesDetails

查询VDC树和资源统计。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.1/vdcs/d865cf69-cddd-42fe-8cbc-022b07ceceaf/trees/details"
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
- 请求方式：`GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/trees/details`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --contain_manager
    optional    boolean    query    是否包含业务主管信息。
  --expect
    optional    string    query    需要查询的范围,支持范围。长度在0-256位。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowVDCTreesDetails --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "downs": [
    {
      "create_at": 1689719852000,
      "create_user_id": "fe5c3cde7ac14b99875b5182dfbe4b0a",
      "create_user_name": "mo_bss_admin",
      "description": null,
      "ecs_count": 0,
      "evs_count": 0,
      "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
      "group_count": 0,
      "hwc_group_count": 1,
      "id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97",
      "instance_count": "0",
      "level": 1,
      "name": "xxxxx",
      "project_count": 2,
      "project_use_count": 0,
      "quotas": "{\"cpu_quota\":-1,\"cpu_used\":0,\"ecs_instance_quota\":-1,\"ecs_instance_used\":0,\"storage_quota\":-1,\"storage_used\":0,\"memory_quota\":-1,\"memory_used\":0}",
      "region_count": 1,
      "risk_region_count": 0,
      "upper_vdc_id": "0",
      "user_count": 7
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
