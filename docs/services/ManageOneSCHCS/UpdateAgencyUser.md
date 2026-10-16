# UpdateAgencyUser

'修改代维管理员'

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23"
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
- 请求方式：`PUT /rest/vdc/v3.0/agencies/users/{{user_id}}`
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
  --user.access_mode
    optional    string    body    访问方式，取值0、1、2， 分别表示控制台访问或编程访问、控制台访问、编程访问。
  --user.agency_description
    optional    string    body    委托描述。
  --user.agency_display_name
    optional    string    body    委托显示名。
  --user.areacode
    optional    string    body    国际区号，长度：0到10个字符。
  --user.auth_type
    optional    string    body    用户类型。枚举值：'0','1','2','5','6'，默认值为'0'。为'0'表示本地认证，为'1'表示SAML认证，为'2'表示LDAP认证，为'5'表示CAS认证，为'6'表示OAuth认证。
  --user.description
    optional    string    body    说明，不能包含<或>字符，长度：0到255个字符。
  --user.display_name
    optional    string    body    用户别名，由除">"和"<"之外的字符组成，0-128个字符。
  --user.email
    optional    string    body    邮箱，符合邮箱格式，长度：0到64个字符。
  --user.enabled
    optional    string    body    用户状态，枚举值：true或false，默认为true。为false时，表示用户处于停用状态
  --user.is_encrypt
    optional    boolean    body    是否加密密码，枚举：true或false，默认是false，为true表示加密密码。
  --user.ldap_id
    optional    string    body    身份提供商标识，当third_type非0时必填。
  --user.mfa_status
    optional    string    body    双因素认证状态。
  --user.phone
    optional    string    body    手机号，长度：0到32个字符 。中国手机号长度为11个字符。
  --user.trust_all_domain_id
    optional    boolean    body    为所有1级VDC做委托，默认为false。本属性仅用于代维管理员。
  --user.trust_domain_id_list.[N]
    optional    array<string>    body    委托的租户ID列表，单次最多支持150个。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateAgencyUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateAgencyUser --skeleton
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
      "access_mode": "value",
      "agency_description": "value",
      "agency_display_name": "value",
      "areacode": "value",
      "auth_type": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "is_encrypt": true,
      "ldap_id": "value",
      "mfa_status": "value",
      "phone": "value",
      "trust_all_domain_id": true,
      "trust_domain_id_list": [
        {}
      ]
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateAgencyUser --cli-profile=profileName --cli-jsonInput=request.json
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
        "description": "ASFasdfsdhsdfasdgxxx",
        "domain_id": "7637e739bd734729b31408120a3c21ea",
        "domain_name": "xxx",
        "id": "7637e739bd734729b31408120a3c21ea",
        "name": "xxx"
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
