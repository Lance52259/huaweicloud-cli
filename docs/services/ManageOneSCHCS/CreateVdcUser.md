# CreateVdcUser

创建VDC用户。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.2/vdcs/{vdc_id}/users"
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
- 请求方式：`POST /rest/vdc/v3.2/vdcs/{{vdc_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --user.name
    required    string    body    用户名，只能由英文字母（不区分大小写）、数字和特殊字符@._-\组成，不能以op_svc、paas_op或\开头，且不能以\结尾,且不能命名为admin,power_user或guest。长度范围是4到32位，第三方用户 LDAP 类型为 AD 时，协议约束用户名长度不能超过20。
  --user.access_mode
    optional    string    body    访问方式，取值0、1、2， 分别表示控制台访问或编程访问、控制台访问、编程访问。
  --user.areacode
    optional    string    body    国际区号，只能为数字，长度：0到10个字符。
  --user.auth_type
    optional    string    body    用户类型。枚举值：'0','1','2','4','5','6'，默认值为'0'。为'0'表示本地认证，为'1'表示SAML认证，为'2'表示LDAP认证，为'4'表示机机用户，为'5'表示CAS认证，为'6'表示OAuth认证。
  --user.description
    optional    string    body    说明，不能包含<或者>字符。长度：0到255个字符。
  --user.display_name
    optional    string    body    用户别名，由除">"和"<"之外的字符组成，0-128个字符。
  --user.email
    optional    string    body    邮箱，符合邮箱格式，长度：0到64个字符。
  --user.enabled
    optional    boolean    body    用户状态，枚举值：true和false，默认为true。为false时，表示用户处于停用状态。
  --user.is_encrypt
    optional    boolean    body    是否加密密码，枚举：true或false，默认是false，为true表示加密密码。
  --user.ldap_id
    optional    string    body    ldap ID。
  --user.password
    optional    string    body    密码，包含以下四种字符的三种： 大写字母、小写字母、数字、特殊字符(除<和>字符)，且必须包含特殊字符，不能包含名字正序或逆序。长度：8到32个字符；不输入密码时，需要输入邮箱。
  --user.phone
    optional    string    body    手机号，只能为数字，长度：0到32个字符。中国手机号长度为11个字符。
  --user.preseted
    optional    boolean    body    是否是预置预置，枚举：true或false，默认是false，为true表示预置用户。
  --user.source
    optional    string    body    区分用户的来源，枚举值：AUTH、IAM或SC，默认是SC。
  --user.tags.[N].key
    optional    string    body    标签key。
  --user.tags.[N].value
    optional    string    body    标签value。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateVdcUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateVdcUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "user": {
      "access_mode": "value",
      "areacode": "value",
      "auth_type": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": true,
      "is_encrypt": true,
      "ldap_id": "value",
      "name": "value",
      "password": "value",
      "phone": "value",
      "preseted": true,
      "source": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateVdcUser --cli-profile=profileName --cli-jsonInput=request.json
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
    "access_mode": "0",
    "auth_type": "0",
    "create_at": 1621327410000,
    "description": null,
    "display_name": "",
    "domain_id": "ed089c22886c47d29549513c7c204cd6",
    "domain_name": "domain1",
    "enabled": true,
    "group_count": null,
    "id": "682a21734f2545ff9dbc27921b55e609",
    "ldap_id": null,
    "login_at": 0,
    "name": "vdcuser776",
    "preseted": false,
    "tag": "all",
    "user_type": "tenant",
    "vdc_id": "7ee201a4-a759-4b3a-a9cc-cff7254358fe",
    "vdc_name": "vdcxxx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
