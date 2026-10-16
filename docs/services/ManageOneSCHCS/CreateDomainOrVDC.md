# CreateDomainOrVDC

创建VDC rest接口，支持创建1~5级VDC。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.1/vdcs"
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
- 请求方式：`POST /rest/vdc/v3.1/vdcs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc.name
    required    string    body    VDC名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。
  --vdc.upper_vdc_id
    required    string    body    上级VDC id，长度在1-36之间，只能包含小写字母、数字、中划线。
  --vdc.admin_group
    optional    boolean    body    是否创建VDC管理员用户组。
  --vdc.cloud_federation_rate
    optional    string    body    云联邦费用上限。-1：不限制；大于0：限制。取值范围：0-999999999999.99。
  --vdc.description
    optional    string    body    描述，长度在0-255之间，不能包含"<"和">"。
  --vdc.domain_description
    optional    string    body    描述，长度在0-255之间，不能包含"<"和">"。
  --vdc.domain_id
    optional    string    body    租户 id，长度在1-36之间，只能包含小写字母、数字、中划线。
  --vdc.domain_name
    optional    string    body    租户名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。
  --vdc.enterprise_detail.domain
    optional    string    body    华为云域名称，长度在0-255位。
  --vdc.enterprise_detail.domainId
    optional    string    body    华为云域标识，长度在0-36位。
  --vdc.enterprise_detail.identityProviderDesc
    optional    string    body    云联邦描述，长度在0-255位。
  --vdc.enterprise_detail.identityProviderId
    optional    string    body    云联邦名称，长度在0-255位。
  --vdc.enterprise_detail.type
    optional    string    body    华为云类型，长度在0-36位。
  --vdc.enterprise_detail.url
    optional    string    body    华为云url，长度在0-2048位。
  --vdc.enterprise_detail.userName
    optional    string    body    华为云用户，长度在0-64位。
  --vdc.enterprise_id
    optional    string    body    华为云账户，长度为0-36位。
  --vdc.extra
    optional    string    body    扩展信息，包含manager，phone和email。manager表示业务主管，phone表示业务主管手机，email表示业务主管邮箱。必须为JSON字符串，参考值："{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}"。
  --vdc.is_domain
    optional    boolean    body    是否为租户。
  --vdc.ldap_id
    optional    string    body    AD id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --vdc.mfa_status
    optional    boolean    body    该租户下用户是否开启双因子认证，false默认不开启。
  --vdc.other_cloud_federation_rate
    optional    string    body    下级VDC云联邦费用上限。-1：不限制；大于0：限制。取值范围：0-999999999999.99。
  --vdc.processes.process_id
    optional    string    body    审批流程ID，长度为1-36个字符。
  --vdc.processes.status
    optional    string    body    关联操作，只能是add，modify，delete。
  --vdc.status
    optional    boolean    body    是否开通云联邦，true表示开通，false表示未开通。
  --vdc.tag
    optional    string    body    租户类型。
  --vdc.tags.[N].key
    optional    string    body    标签key。
  --vdc.tags.[N].value
    optional    string    body    标签value。
  --vdc.third_type
    optional    string    body    对接类型，1表示对接SAML，2表示对接ldap，5表示对接CAS，6表示对接OAuth
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateDomainOrVDC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateDomainOrVDC --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vdc": {
      "admin_group": true,
      "cloud_federation_rate": "value",
      "description": "value",
      "domain_description": "value",
      "domain_id": "value",
      "domain_name": "value",
      "enterprise_detail": {
        "domain": "value",
        "domainId": "value",
        "identityProviderDesc": "value",
        "identityProviderId": "value",
        "type": "value",
        "url": "value",
        "userName": "value"
      },
      "enterprise_id": "value",
      "extra": "value",
      "is_domain": true,
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "other_cloud_federation_rate": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      },
      "status": true,
      "tag": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "third_type": "value",
      "upper_vdc_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateDomainOrVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "vdc": {
    "all_quotas": "1",
    "cloud_federation_rate": null,
    "create_at": 1706257731326,
    "create_user_id": "6b5f5bf831984d4da5e6967d64ca04fb",
    "create_user_name": null,
    "default_project": null,
    "default_project_name": null,
    "description": "",
    "domain_description": null,
    "domain_id": "1a66c7bcb4164c60b876e0a51f50ec67",
    "domain_name": null,
    "enabled": 1,
    "enterprise_detail": null,
    "enterprise_id": null,
    "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
    "id": "c5d78689-2355-4b17-9ccb-a43d9d88bca6",
    "is_domain": false,
    "ldap_id": null,
    "level": 4,
    "mfa_status": false,
    "name": "test_fanhuizhi",
    "processes": null,
    "regions": [],
    "status": false,
    "tag": "vdc",
    "third_type": "0",
    "upper_vdc_id": "ecbfbe46-d14b-4ef3-a045-1b85af3b36a6"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
