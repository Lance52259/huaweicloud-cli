# ShowUserDetail

查询用户详情。
接口已废弃，建议使用GET /rest/vdc/v3.2/users/{user_id}替代。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/users/2ab7110a69b24b91861264b62ab36e23"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|100次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/users/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --domain_name
    optional    string    query    租户名称。
  --type
    optional    string    query    当type=id时user_id代表用户id，当type=name时user_id代表用户名，枚举值：name和id，默认值：id。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowUserDetail --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "federation_regions": [],
  "limit_access": "true",
  "lock_period": null,
  "login_config": {
    "end_date": "",
    "end_time": "23:59:59",
    "start_date": "",
    "start_time": "00:00:00"
  },
  "user": {
    "access_mode": "1",
    "areacode": null,
    "description": null,
    "display_name": "q",
    "domain_id": "15bcc80d3b3a45c9ac03e48744ad05b5",
    "domain_name": "xxxxx",
    "email": "",
    "enabled": "true",
    "groups": [
      {
        "description": "SecurityAdministrators",
        "domain_id": "6ff2a386c4d44a1693a3475704ce1009",
        "id": "085b911199e740dcb26ad9a72330fa39",
        "name": "SecurityAdministrators",
        "role_id": "AuthSecurityAdministrators",
        "role_name": null,
        "vdc_id": "e8a876e3-6758-40f2-9f3e-084af5079aa1",
        "vdc_name": "mo_bss_admin"
      }
    ],
    "id": "78832b84225240be891c6847e094e7d3",
    "ldap_id": null,
    "ldap_name": null,
    "level": "1",
    "login_at": null,
    "name": "12121",
    "phone": "",
    "preseted": false,
    "projects": [
      {
        "description": "",
        "iam_project_name": "cn-global-137_211",
        "id": "62959875960d4b05ba16980f9d270424",
        "name": "cn-global-137_211",
        "region_id": "cn-global-137"
      }
    ],
    "resource_tenant_id": null,
    "roles": [
      {
        "description": "role_role_view_para_desc_content_vdcServiceManager_value",
        "display_name": "VDC Admin",
        "id": "00000000-0000-0000-0000-000000000001",
        "name": "vdcServiceManager",
        "user_role_type": null
      }
    ],
    "second_verify": "false",
    "sm_tag": "all",
    "tag": "vdc",
    "top_vdc_id": "184a5991-3b70-4d35-b29b-a1b8478345f4",
    "user_type": "0",
    "vdc_id": "184a5991-3b70-4d35-b29b-a1b8478345f4"
  },
  "whiteList": []
}
```

## 常见错误码

该云服务暂无内置错误码数据。
