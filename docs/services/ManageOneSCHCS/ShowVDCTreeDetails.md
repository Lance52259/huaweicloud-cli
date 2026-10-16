# ShowVDCTreeDetails

查询VDC树和资源统计(响应体extra，quotas字段暂不支持)。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/d865cf69-cddd-42fe-8cbc-022b07ceceaf/trees/details"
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
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/trees/details`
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
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowVDCTreeDetails --cli-profile=profileName --vdc_id=value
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
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "",
      "ecs_count": 0,
      "evs_count": 0,
      "extra": null,
      "group_count": 0,
      "hwc_group_count": 0,
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "instance_count": null,
      "level": 1,
      "name": "xxx",
      "project_count": 25,
      "project_use_count": 0,
      "quotas": null,
      "region_count": 2,
      "risk_region_count": 0,
      "upper_vdc_id": "0",
      "user_count": 2
    }
  ],
  "uppers": [
    {
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "",
      "ecs_count": 0,
      "evs_count": 0,
      "extra": null,
      "group_count": 0,
      "hwc_group_count": 0,
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "instance_count": null,
      "level": 1,
      "name": "xxx",
      "project_count": 25,
      "project_use_count": 0,
      "quotas": null,
      "region_count": 2,
      "risk_region_count": 0,
      "upper_vdc_id": "0",
      "user_count": 2
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
