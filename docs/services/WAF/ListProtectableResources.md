# ListProtectableResources

查询可防护的资源列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/host/protectable-resources/{{resource_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释：**
    租户的regionId
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --resource_type
    required    string    path    **参数解释：**
    查询的防护资源类型，目前支持的资源类型为:elb
    **约束限制：**
    不涉及
    **取值范围：**
    - elb
    
    **默认取值：**
    elb
  --vpc_id
    optional    string    query    **参数解释：**
    负载均衡器所在VPC ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ListProtectableResources --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].loadbalancer_name
    string    **参数解释：**
    负载均衡器名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].loadbalancer_id
    string    **参数解释：**
    负载均衡器ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].domain_id
    string    **参数解释：**
    负载均衡器所属的账号ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].project_id
    string    **参数解释：**
    负载均衡器所在的项目ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].listeners.[N].name
    string    **参数解释：**
    监听器的名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].listeners.[N].id
    string    **参数解释：**
    监听器的ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].listeners.[N].protocol
    string    **参数解释：**
    监听器的监听协议
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].listeners.[N].protocol_port
    integer    **参数解释：**
    监听器的监听端口
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].eips.[N].eip_id
    string    **参数解释：**
    弹性IP的ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].eips.[N].eip_address
    string    **参数解释：**
    弹性IP的IP地址
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].eips.[N].ip_version
    integer    **参数解释：**
    IP版本号
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  total
    integer    **参数解释：**
    全部可防护资源的数量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "eips": [
        {
          "eip_address": "215.252.12.161",
          "eip_id": "1a30a8ab-a784-4cff-9a33-f2b8f08147ee",
          "ip_version": 4
        }
      ],
      "listeners": [],
      "loadbalancer_id": "f852d5f8-3389-44cc-a149-638218a2db3e",
      "loadbalancer_name": "elb-b4d6"
    },
    {
      "eips": [
        {
          "eip_address": "100.95.157.22",
          "eip_id": "3c970c9d-04b6-4e85-befd-63a66f846ca7",
          "ip_version": 4
        }
      ],
      "listeners": [
        {
          "id": "63d7cafc-d038-4e53-9ad3-7ad5b7913a16",
          "name": "listener_HTTPS_550",
          "protocol": "HTTPS",
          "protocol_port": 550
        },
        {
          "id": "a1dbe63c-4893-4242-9b0e-b01a4e83df37",
          "name": 443,
          "protocol": "HTTPS",
          "protocol_port": 443
        },
        {
          "id": "f32f50fb-5814-43ba-810f-226dd16c9dc7",
          "name": 80,
          "protocol": "HTTP",
          "protocol_port": 80
        }
      ],
      "loadbalancer_id": "fc9ec130-17b8-41aa-9b2e-68ef3fd37d7f",
      "loadbalancer_name": "elb-49e8"
    }
  ],
  "total": 1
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
