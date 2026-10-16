# ShowSubscriptionInfo

查询租户订购信息，包括云模式包周期、按需计费、独享模式

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/subscription`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud WAF ShowSubscriptionInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    integer    **参数解释：**
    云模式版本
    **取值范围：**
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
    boolean    **参数解释：**
    是否为新用户
    **取值范围：**
    不涉及
  premium.purchased
    boolean    **参数解释：**
    是否开通独享模式
    **取值范围：**
    不涉及
  premium.total
    integer    **参数解释：**
    独享实例数量，包括elb
    **取值范围：**
    不涉及
  premium.elb
    integer    **参数解释：**
    elb实例数量
    **取值范围：**
    不涉及
  premium.dedicated
    integer    **参数解释：**
    独享WAF实例数量
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "isNewUser": false,
  "premium": {
    "dedicated": 8,
    "elb": 0,
    "purchased": true,
    "total": 8
  },
  "resources": [
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": "2022-12-07T15:59:59Z",
      "resourceId": "d2759a06ed844b9c9837bb76326ca656",
      "resourceSize": null,
      "resourceSpecCode": "waf.enterprise",
      "resourceType": "hws.resource.type.waf",
      "status": 0
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": "2022-12-07T15:59:59Z",
      "resourceId": "6a5a4b06dbcd4cc5be6ff88bcd988046",
      "resourceSize": 5,
      "resourceSpecCode": "waf.expack.rule.enterprise",
      "resourceType": "hws.resource.type.waf.rule",
      "status": 0
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": "2022-12-07T15:59:59Z",
      "resourceId": "a9202ca8704740b6a1e0481c80bd4255",
      "resourceSize": 10,
      "resourceSpecCode": "waf.expack.domain.enterprise",
      "resourceType": "hws.resource.type.waf.domain",
      "status": 0
    }
  ],
  "type": 3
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
