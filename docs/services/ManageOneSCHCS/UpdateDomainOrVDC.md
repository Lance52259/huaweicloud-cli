# UpdateDomainOrVDC

更新VDC。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.1/vdcs/{vdc_id}"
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
- 请求方式：`PUT /rest/vdc/v3.1/vdcs/{{vdc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --vdc.cloud_federation_rate
    optional    string    body    云联邦费用上限。-1：不限制；大于0：限制。取值范围：0-999999999999.99。
  --vdc.description
    optional    string    body    描述，长度在0-255之间，不能包含"<"和">"。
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
    optional    string    body    华为云账户。长度为0-255位。
  --vdc.extra
    optional    string    body    扩展信息，包含manager，phone和email。manager表示业务主管，phone表示业务主管手机，email表示业务主管邮箱。长度为0-1024位。
  --vdc.is_domain
    optional    boolean    body    是否租户或者VDC。
  --vdc.is_modify_domain_sync
    optional    boolean    body    是否同步修改租户信息。仅支持1级VDC。
  --vdc.ldap_id
    optional    string    body    AD id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --vdc.mfa_status
    optional    boolean    body    是否修改双因子认证开关，true开启，false不开启。
  --vdc.name
    optional    string    body    VDC名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。创建VDC时，必传。
  --vdc.other_cloud_federation_rate
    optional    string    body    下级VDC云联邦费用上限。-1：不限制；大于0：限制。取值范围：0-999999999999.99。
  --vdc.processes.process_id
    optional    string    body    审批流程ID，长度为1-36个字符。
  --vdc.processes.status
    optional    string    body    关联操作，只能是add，modify，delete。
  --vdc.status
    optional    boolean    body    是否开通云联邦，true表示开通，false表示未开通。
  --vdc.third_type
    optional    string    body    对接类型，1表示对接SAML，2表示对接ldap，5表示对接CAS，6表示对接OAuth
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateDomainOrVDC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateDomainOrVDC --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vdc": {
      "cloud_federation_rate": "value",
      "description": "value",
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
      "is_modify_domain_sync": true,
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "other_cloud_federation_rate": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      },
      "status": true,
      "third_type": "value"
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateDomainOrVDC --cli-profile=profileName --cli-jsonInput=request.json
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
    "description": "321",
    "domain_id": "6e7b5580647e47349d21c089b95354f9",
    "id": "be6d9587-d435-4045-a36a-faf729bad4bb",
    "level": 1,
    "name": "vdcv31_1",
    "upper_vdc_id": "0"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
