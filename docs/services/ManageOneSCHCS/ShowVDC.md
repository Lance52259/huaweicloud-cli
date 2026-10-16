# ShowVDC

根据VDC id查询其详情。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|300次/分钟|
|吞吐量|90次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --is_domain
    optional    string    query    是否为租户，1代表是，0代表不是。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowVDC --cli-profile=profileName --vdc_id=value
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
    "create_at": 1685376828000,
    "create_user_id": "xxx",
    "create_user_name": "xxx",
    "description": "",
    "domain_id": "xxx",
    "domain_name": "xxx",
    "ecs_used": 0,
    "enabled": true,
    "enterprise_id": null,
    "enterprise_project_id": null,
    "evs_used": 0,
    "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
    "frozen_types": "1,3",
    "id": "ae6cb239f7514d94ab7508c4153c3a70",
    "ldap_id": null,
    "ldap_name": "",
    "level": 0,
    "mfa_status": "0",
    "modify_at": 1685376828000,
    "name": "xxx",
    "process_id": null,
    "project_count": 0,
    "regions": [],
    "resource_status": "4",
    "tag": "vdc",
    "third_type": null,
    "top_vdc_id": "xxx",
    "upper_vdc_id": "-1",
    "upper_vdc_name": null,
    "utc_create_at": null
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
