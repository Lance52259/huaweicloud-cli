# ChangePrepaidCloudWaf

变更包周期云模式waf规格。注：
 - 变更某产品规格的前提是必须已购买该产品 
 - 云模式支持版本降配，扩展包支持减少数量，最少可以到0 
 - 不支持同时升降配，如增加域名扩展包数量，同时减少规则扩展包数量

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/subscription/batchalter/prepaid-cloud-waf`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --is_auto_pay
    required    boolean    body    是否自动支付  
     - false: 否（需要客户手动去支付）  
     - true：是（自动支付）
  --project_id
    required    string    body    项目id
  --bandwidth_expack_product_info.resource_size
    optional    integer    body    扩展包数量
  --domain_expack_product_info.resource_size
    optional    integer    body    扩展包数量
  --rule_expack_product_info.resource_size
    optional    integer    body    扩展包数量
  --waf_product_info.resource_spec_code
    optional    string    body    waf规格 
     - professional：标准版 
     - enterprise：专业版 
     - ultimate：企业版
```

## 请求示例

1. 执行 `hcloud WAF ChangePrepaidCloudWaf --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ChangePrepaidCloudWaf --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_expack_product_info": {
      "resource_size": 1
    },
    "domain_expack_product_info": {
      "resource_size": 1
    },
    "is_auto_pay": true,
    "project_id": "value",
    "rule_expack_product_info": {
      "resource_size": 1
    },
    "waf_product_info": {
      "resource_spec_code": "value"
    }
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
hcloud WAF ChangePrepaidCloudWaf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderId
    string    订单id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderId": "38ff0cb9a10e4d5293c642bc0350fa6d"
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
