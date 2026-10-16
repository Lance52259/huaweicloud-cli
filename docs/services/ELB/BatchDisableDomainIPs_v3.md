# BatchDisableDomainIPs

批量将IP地址从ELB实例域名解析中移除。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/dns/ips/batch-disable`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ips.[N].ip_address
    optional    string    body    **参数解释**：IPv4或IPv6地址。
    
    **约束限制**：必须是当前负载均衡器绑定的私网地址或者公网地址。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB BatchDisableDomainIPs/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ips.[N].enable
    boolean    **参数解释**：IP地址是否已加入到域名解析。
    
    **取值范围**：
    - true：已加入域名解析。
    - false：未加入域名解析。
  ips.[N].ip_address
    string    **参数解释**：IPv4或IPv6地址。
    
    **约束限制**：必须是当前负载均衡器绑定的私网地址或者公网地址。
  ips.[N].type
    string    **参数解释**：IP地址类型。
    
    **取值范围**：
    - vip：私网IP。
    - eip：公网IP。
  ips.[N].domain_name
    string    **参数解释**：当前IP地址关联的负载均衡实例域名。
    
    **约束限制**：
    - 如果IP为私网类型，则这里为负载均衡实例的私网域名。
    - 如果IP为公网类型，则这里为负载均衡实例的公网域名。
  ips.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：不涉及
  ips.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ips": [
    {
      "created_at": "2026-01-29T07:08:09Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf-internal.elb.elb-test",
      "enable": false,
      "ip_address": "192.168.0.166",
      "type": "vip",
      "updated_at": "2026-01-29T07:08:28Z"
    },
    {
      "created_at": "2026-01-29T06:57:26Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf.elb.example.com",
      "enable": false,
      "ip_address": "10.83.50.35",
      "type": "eip",
      "updated_at": "2026-01-29T06:57:26Z"
    }
  ],
  "request_id": "e7324226f3df8dedcd1e6a5a8b93b1bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
