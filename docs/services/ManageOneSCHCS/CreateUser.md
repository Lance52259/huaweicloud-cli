# CreateUser

创建用户,可以创建运营管理员,代维管理员（创建VDC下用户使用POST /rest/vdc/v3.2/vdcs/{vdc_id}/users）。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/users"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|6000ms|
|TP99.9请求时延|8000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vdc/v3.0/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user.name
    required    string    body    用户名，只能由英文字母（不区分大小写）、数字和特殊字符@._-\组成，不能以op_svc、paas_op或\开头，且不能以\结尾,且不能命名为admin,、power_user、或guest。长度范围是4到32位。
  --user.roles.[N]
    required    array<string>    body    用户角色列表。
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
  --tags.[N].key
    optional    string    body    标签key。
  --tags.[N].value
    optional    string    body    标签value。
  --tenant_id
    optional    string    body    用户归属的租户id，创建VDC下用户为VDC ID，创建运营管理员为运营管理员的domain_id，创建代维管理员忽略此字段。长度：1到36个字符。
  --user.areacode
    optional    string    body    国际区号，只能为数字，长度：0到10个字符。
  --user.description
    optional    string    body    说明，不能包含<或者>字符。长度：0到255个字符。
  --user.display_name
    optional    string    body    用户别名，由除">"和"<"之外的字符组成，0-128个字符。
  --user.email
    optional    string    body    邮箱，符合邮箱格式，长度：0到64个字符。
  --user.enabled
    optional    string    body    用户状态，枚举值：true和false，默认为true。为false时，表示用户处于停用状态。
  --user.group_id
    optional    string    body    用户组ID。
  --user.is_encrypt
    optional    boolean    body    是否加密密码，枚举：true或false，默认是false，为true表示加密密码。
  --user.ldap_id
    optional    string    body    ldap ID。
  --user.password
    optional    string    body    密码，包含以下四种字符的三种： 大写字母、小写字母、数字、特殊字符(除<和>字符)，且必须包含特殊字符，不能包含名字正序或逆序。长度：8到32个字符 。
  --user.phone
    optional    string    body    手机号，只能为数字，长度：0到32个字符。中国手机号长度为11个字符。
  --user.preseted
    optional    boolean    body    是否是预置用户，枚举：true或false，默认是false，为true表示预置用户。
  --user.projects.[N]
    optional    array<string>    body    用户资源空间列表。
  --user.random_pwd_flag
    optional    string    body    随机密码，枚举值：true和false，默认为false。为true时，表示使用随机密码。
  --user.source
    optional    string    body    区分用户的来源，枚举值：AUTH、IAM或SC，默认是SC。
  --user.trust_all_domain_id
    optional    boolean    body    为所有1级VDC做委托，默认为false。本属性仅用于代维管理员。
  --user.trust_domain_id_list.[N]
    optional    array<string>    body    委托的租户ID列表，单次最多支持150个。本属性仅用于代维管理员。
  --user.user_type
    optional    string    body    用户类型。枚举值：'0','1','2','4','5','6'，默认值为'0'。为'0'表示本地认证，为'1'表示SAML认证，为'2'表示LDAP认证，为'4'表示机机用户，为'5'表示CAS认证，为'6'表示OAuth认证。
  --user.vrm_user_id
    optional    string    body    vrm 用户Id。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateUser --skeleton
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
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tenant_id": "value",
    "user": {
      "areacode": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "group_id": "value",
      "is_encrypt": true,
      "ldap_id": "value",
      "name": "value",
      "password": "value",
      "phone": "value",
      "preseted": true,
      "projects": [
        {}
      ],
      "random_pwd_flag": "value",
      "roles": [
        {}
      ],
      "source": "value",
      "trust_all_domain_id": true,
      "trust_domain_id_list": [
        {}
      ],
      "user_type": "value",
      "vrm_user_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user": {
    "id": "11449da66aeb467b988c610667858f68"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
