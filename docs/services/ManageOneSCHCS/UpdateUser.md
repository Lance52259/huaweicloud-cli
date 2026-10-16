# UpdateUser

修改用户。
接口已废弃，建议使用PUT /rest/vdc/v3.2/users/{user_id}替代。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/users/2ab7110a69b24b91861264b62ab36e23"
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
- 请求方式：`PUT /rest/vdc/v3.0/users/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --acls.[N]
    optional    array<string>    body    登录IP地址控制策略ID。该参数已废弃。设置用户访问策略具体操作请参见产品文档中的“操作维护 > 用户指南 > 运营管理 > 安全策略 > 管理访问策略”章节。
  --limit_access
    optional    string    body    是否限制访问时间。该参数已废弃。设置用户访问策略具体操作请参见产品文档中的“操作维护 > 用户指南 > 运营管理 > 安全策略 > 管理访问策略”章节。
  --lock_period
    optional    string    body    未登录禁用周期。该参数已废弃。设置用户登录验证策略具体操作请参见产品文档中的“操作维护 > 用户指南 > 运营管理 > 安全策略 > 设置登录验证策略”章节。
  --login_config.end_date
    optional    string    body    loginConfig被选中时，此项必填，结束日期， YYYY-MM-DD 例如2017-11-07。
  --login_config.end_time
    optional    string    body    loginConfig被选中时，此项必填，结束时间， UTC时间， HH:MM:SS 。范围：00:00:00-23:59:59，例如12:05:00
  --login_config.start_date
    optional    string    body    loginConfig被选中时，此项必填，开始日期， YYYY-MM-DD 例如2017-11-07。
  --login_config.start_time
    optional    string    body    loginConfig被选中时，此项必填，开始时间， UTC时间， HH:MM:SS 。范围：00:00:00-23:59:59，例如12:05:00
  --user.areacode
    optional    string    body    国际区号，长度：0到10个字符。
  --user.description
    optional    string    body    说明，不能包含<或>字符，长度：0到255个字符。
  --user.display_name
    optional    string    body    用户别名，由除">"和"<"之外的字符组成，0-128个字符。
  --user.email
    optional    string    body    邮箱，符合邮箱格式，长度：0到64个字符。
  --user.enabled
    optional    string    body    用户状态，枚举值：true或false，默认为true。为false时，表示用户处于停用状态
  --user.phone
    optional    string    body    手机号，长度：0到32个字符 。中国手机号长度为11个字符。
  --user.roles.[N]
    optional    array<string>    body    用户变更的角色列表，只有是VDC下的非一级VDC管理员用户才可以进行角色变更，且不能是机机账号调用。
  --user.vdc_id
    optional    string    body    变更归属VDC使用的id，只有是VDC下的非一级VDC管理员用户才可以进行归属VDC变更。长度：1到36个字符
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "acls": [
      {}
    ],
    "limit_access": "value",
    "lock_period": "value",
    "login_config": {
      "end_date": "value",
      "end_time": "value",
      "start_date": "value",
      "start_time": "value"
    },
    "user": {
      "areacode": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "phone": "value",
      "roles": [
        {}
      ],
      "vdc_id": "value"
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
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
    "description": "xxxx",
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
