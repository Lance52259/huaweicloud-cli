# CreateCloudWafPostPaidResource

开通云模式按需计费接口

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/postpaid`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    **参数解释：**
    局点ID
    **约束限制：**
    华为云支持的局点ID
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --console_area
    required    string    body    租户所在的站点
    - hec-hk：华为云国际站
    - hws：华为云大陆站
  --extend_params
    optional    object    body    **参数解释：**
    扩展参数
    **取值范围：**
    不涉及
  --postpaid_name
    optional    string    body    **参数解释：**
    按需功能名称
    **取值范围：**
     - CLOUD_WAF：按需云模式
     - LARGE_MODEL_FIREWALL_AI_GUARD_DETECT: AI安全护栏
```

## 请求示例

1. 执行 `hcloud WAF CreateCloudWafPostPaidResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateCloudWafPostPaidResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "console_area": "value",
    "extend_params": "value",
    "postpaid_name": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF CreateCloudWafPostPaidResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    integer    云模式版本 
     - -2：已冻结 
     - -1：未订购 
     - 2：标准版 
     - 3：专业版 
     - 4：企业版 
     - 7: 入门版 
     - 22：按需版本
  resources.[N].resourceId
    string    **参数解释：**
    资源id
    **取值范围：**
    不涉及
  resources.[N].cloudServiceType
    string    **参数解释：**
    云服务产品对应的云服务类型
    **取值范围：**
    不涉及
  resources.[N].resourceType
    string    **参数解释：**
    云服务产品的资源类型
    **取值范围：**
     - hws.resource.type.waf：云模式包周期WAF
     - hws.resource.type.waf.domain：云模式包周期WAF域名扩展包
     - hws.resource.type.waf.bandwidth：云模式包周期WAF带宽扩展包
     - hws.resource.type.waf.rule：云模式包周期WAF规则扩展包
     - hws.resource.type.waf.payperuserequest：Web应用防火墙按需请求 
     - hws.resource.type.waf.payperusedomain：Web应用防火墙按需域名
     - hws.resource.type.waf.payperuserule：Web应用防火墙按需规则
  resources.[N].resourceSpecCode
    string    **参数解释：**
    云服务产品的资源规格
    **取值范围：**
    不涉及
  resources.[N].status
    integer    **参数解释：**
    资源状态
    **取值范围：**
     - 0：解冻/正常 
     - 1：冻结 
     - 2：删除
  resources.[N].expireTime
    string    **参数解释：**
    资源到期时间
    **取值范围：**
    不涉及
  resources.[N].resourceSize
    integer    **参数解释：**
    资源数量
    **取值范围：**
    不涉及
  resources.[N].timestamp
    integer    **参数解释：**
    资源创建时间
    **取值范围：**
    不涉及
  resources.[N].relativeType
    integer    **参数解释：**
    当资源项为附属资源(域名扩展包/带宽扩展包/规则扩展包/高阶功能扩展包),描述附属资源与主资源的关系
    **取值范围：**
     - 0：附属资源与主资源为挂载关系
     - 1：附属资源与主资源为绑定关系
     - 2：从属关系
  resources.[N].region
    string    **参数解释：**
    华为云区域ID,资源所属的区域id
    **取值范围：**
    不涉及
  isNewUser
    boolean    是否为新用户
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "isNewUser": false,
  "resources": [
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": null,
      "resourceId": "71f5de5f03414225b79be43ee3dc6bae",
      "resourceSize": null,
      "resourceSpecCode": "waf.payperuse.domain",
      "resourceType": "hws.resource.type.waf.payperusedomain",
      "status": 0
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": null,
      "resourceId": "eb0760007a0b43fd9e445f5ce810f4c4",
      "resourceSize": null,
      "resourceSpecCode": "waf.payperuse.request",
      "resourceType": "hws.resource.type.waf.payperuserequest",
      "status": 0
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": null,
      "resourceId": "6cae8a4d8074499d8c3bda687d63c4f9",
      "resourceSize": null,
      "resourceSpecCode": "waf.payperuse.rule",
      "resourceType": "hws.resource.type.waf.payperuserule",
      "status": 0
    }
  ],
  "type": 22
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
