# ShowAgencyUser

查询代维管理员详情。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/agencies/users/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowAgencyUser --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit_access": "true",
  "lock_period": null,
  "login_config": {
    "end_date": "",
    "end_time": "23:59:59",
    "start_date": "",
    "start_time": "00:00:00"
  },
  "user": {
    "areacode": null,
    "createAt": null,
    "description": "test222222",
    "display_name": "ffffff",
    "domain_id": "94b23ad2667b425d8898dfc2275f0b45",
    "domain_name": "audn_0b7b2658-0323-4980-88c1-25e",
    "email": "",
    "enabled": "true",
    "id": "a08884c2ad054743ab3d1b6c7e32d16e",
    "level": null,
    "name": "xxx",
    "phone": "",
    "resource_tenant_id": "",
    "roles": [
      {
        "description": "role_role_view_para_desc_content_agencyMananger_value",
        "display_name": "Agency Admin",
        "id": "00000000-0000-0000-0000-000000000004",
        "name": "agencyManager",
        "user_role_type": null
      }
    ],
    "trust_vdc_list": [
      {
        "agency_id": "8c327638bd1c4a06a2a7bcb718381a4d",
        "agency_name": "aN_3b3d1250-2b24-4477-ba8d-f9488",
        "crs_account": [
          {
            "agency_name": "xxxxx",
            "id": "xxx"
          },
          {
            "agency_name": "yyyyy",
            "id": "yyy"
          }
        ],
        "description": "ASFasdfsdhsdfasdgxxx",
        "domain_id": "7637e739bd734729b31408120a3c21ea",
        "domain_name": "xxx",
        "id": "7637e739bd734729b31408120a3c21ea",
        "manager": "xxx",
        "name": "xxx",
        "third_type": null
      }
    ],
    "user_type": "0",
    "vdc_id": null
  },
  "whiteList": []
}
```

## 常见错误码

该云服务暂无内置错误码数据。
