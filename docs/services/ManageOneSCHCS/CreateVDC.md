# CreateVDC

创建VDC 接口，支持创建1~5级VDC（响应体中create_at，domain_description，is_domain，regions，enabled，extra暂不支持）。
接口已废弃，建议使用POST /rest/vdc/v3.1/vdcs替代。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/vdcs"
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
- 请求方式：`POST /rest/vdc/v3.0/vdcs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc.default_project
    required    string    body    是否创建缺省资源空间，0表示不创建，1表示创建（值为1时，字段default_project_name为必传参数）。
  --vdc.description
    required    string    body    描述，长度在0-255之间，不能包含"<"和">"。
  --vdc.name
    required    string    body    VDC名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。
  --vdc.upper_vdc_id
    required    string    body    上级VDC id，长度在1-36之间，只能包含小写字母、数字、中划线。
  --vdc.all_quotas
    optional    string    body    标识VDC是限制配额或不限配额，0为限制配额，1为不限配额，默认为0。
  --vdc.cloud_federation_rate
    optional    string    body    云联邦费用上限，取值范围：0-999999999999.99。
  --vdc.default_project_name
    optional    string    body    默认资源空间名称，以{region_id}开头，只能由英文字母、中文、数字、中划线、下划线或者英文括号组成。长度范围1到64位。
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
    optional    string    body    华为云账户，长度在0-36之间。
  --vdc.extra
    optional    string    body    扩展信息。
  --vdc.ldap_id
    optional    string    body    AD id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --vdc.mfa_status
    optional    boolean    body    该租户下用户是否开启双因子认证，false默认不开启。
  --vdc.processes.process_id
    optional    string    body    审批流程ID，长度为1-36个字符。
  --vdc.processes.status
    optional    string    body    关联操作，只能是add，modify，delete。
  --vdc.regions.[N].action
    optional    string    body    服务操作参数，取值范围 bind，unbind，modify。VDC创建时指定为bind，不校验，配额修改时默认为modify，长度在1-32之间。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].az_id
    optional    string    body    可用分区ID，长度在1-128之间。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].cloud_infra_id
    optional    string    body    资源池ID，长度在1-64之间。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].extend_param
    optional    string    body    拓展参数，只读参数，长度在1-255之间。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].name
    optional    string    body    可用分区名称，长度在1-255之间，只读参数。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].action
    optional    string    body    服务操作参数，取值范围 bind，unbind，modify。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    本级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_used
    optional    number    body    本级配额使用量，取值[0,2147483647]，只读参数。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].max
    optional    integer    body    允许的最大值。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].min
    optional    integer    body    允许的最小值。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    下级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_used
    optional    number    body    下级配额使用量，取值在[0,2147483647]，只读参数。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].resource
    optional    string    body    配额ID，长度在1-255之间。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].service_id
    optional    string    body    配额服务ID，长度在1-255之间。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].status
    optional    string    body    可用分区状态，包含normal、abnormal等，只读参数。
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].type
    optional    string    body    可用分区类型，只读参数，长度在1-512之间。
  --vdc.regions.[N].cloud_infras.[N].cloud_infra_id
    optional    string    body    资源池ID，长度在1-64之间。
  --vdc.regions.[N].cloud_infras.[N].clusters.[N].cluster_id
    optional    string    body    集群ID，只读参数。
  --vdc.regions.[N].cloud_infras.[N].clusters.[N].cluster_name
    optional    string    body    集群名称，只读参数。
  --vdc.regions.[N].cloud_infras.[N].name
    optional    string    body    资源池区名称，长度在1-512之间，只读参数。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].action
    optional    string    body    服务操作参数，取值范围 bind，unbind，modify。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    本级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_used
    optional    number    body    本级配额使用量，取值[0,2147483647]，只读参数。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].max
    optional    integer    body    允许的最大值。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].min
    optional    integer    body    允许的最小值。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    下级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_used
    optional    number    body    下级配额使用量，取值在[0,2147483647]，只读参数。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].resource
    optional    string    body    配额ID，长度在1-255之间。
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].service_id
    optional    string    body    配额服务ID，长度在1-255之间。
  --vdc.regions.[N].cloud_infras.[N].status
    optional    string    body    资源池状态，包含normal、abnormal等，只读参数。
  --vdc.regions.[N].cloud_infras.[N].type
    optional    string    body    资源池区类型，长度在1-255之间，只读参数。
  --vdc.regions.[N].name
    optional    string    body    地域名称，长度在1-512之间，只读参数。
  --vdc.regions.[N].region_id
    optional    string    body    地域ID，长度在1-32之间。必填参数。
  --vdc.regions.[N].status
    optional    string    body    地域状态，如normal,只读参数，长度在1-512之间。
  --vdc.regions.[N].type
    optional    string    body    地域类型，包含private_cloud、public_cloud等，只读参数，长度在1-512之间。
  --vdc.status
    optional    boolean    body    是否开通云联邦，true表示开通，false表示未开通。
  --vdc.tag
    optional    string    body    租户类型。参数已废弃。
  --vdc.third_type
    optional    string    body    对接类型，1表示对接SAML，2表示ldap
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateVDC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateVDC --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vdc": {
      "all_quotas": "value",
      "cloud_federation_rate": "value",
      "default_project": "value",
      "default_project_name": "value",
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
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      },
      "regions": [
        {
          "action": "value",
          "cloud_infras": [
            {
              "available_zones": [
                {
                  "az_id": "value",
                  "cloud_infra_id": "value",
                  "extend_param": "value",
                  "name": "value",
                  "quotas": [
                    {
                      "action": "value",
                      "resources": [
                        {
                          "local_limit": 1,
                          "local_used": 1,
                          "max": 1,
                          "min": 1,
                          "other_limit": 1,
                          "other_used": 1,
                          "resource": "value"
                        }
                      ],
                      "service_id": "value"
                    }
                  ],
                  "status": "value",
                  "type": "value"
                }
              ],
              "cloud_infra_id": "value",
              "clusters": [
                {
                  "cluster_id": "value",
                  "cluster_name": "value"
                }
              ],
              "name": "value",
              "quotas": [
                {
                  "action": "value",
                  "resources": [
                    {
                      "local_limit": 1,
                      "local_used": 1,
                      "max": 1,
                      "min": 1,
                      "other_limit": 1,
                      "other_used": 1,
                      "resource": "value"
                    }
                  ],
                  "service_id": "value"
                }
              ],
              "status": "value",
              "type": "value"
            }
          ],
          "name": "value",
          "region_id": "value",
          "status": "value",
          "type": "value"
        }
      ],
      "status": true,
      "tag": "value",
      "third_type": "value",
      "upper_vdc_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateVDC --cli-profile=profileName --cli-jsonInput=request.json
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
    "createTime": 0,
    "default_project": "0",
    "description": "create VDC test",
    "domain_id": "3eab45118743438db56895230d1b9941",
    "id": "d75bb43d-64b6-4924-af0e-6c002d2ad170",
    "level": 1,
    "name": "vdc_test",
    "upper_vdc_id": "0"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
