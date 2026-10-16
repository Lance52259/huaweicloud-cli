# UpdateUserDefinedDomainConfig

自定义配置负载均衡器域名解析。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/dns/user-defined-config`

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
  --loadbalancer.private_dns_record_set_ttl
    optional    integer    body    **参数解释**：私网域名解析记录在本地DNS服务器的缓存超时时间，单位：秒。域名解析信息更新后，需要等待DNS服务器上的缓存超时才会生效。如果您的域名解析信息经常变更，建议TTL值设置相对小些，反之建议设置相对大些。
    
    **约束限制**：不涉及
    
    **取值范围**：1-2147483647
    
    **默认取值**：300
  --loadbalancer.private_dns_zone_name
    optional    string    body    **参数解释**：私网域名解析所使用的根域名。
    
    **约束限制**：
    - 私网域名解析可以选择私网类型的根域名，也可以选择公网类型的根域名。需要在private_dns_zone_type字段中明确指定。
    - 若启用私网域名解析（private_domain_name_enable=true），则私网根域名不能为空，且必须在云解析服务已注册。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.private_dns_zone_type
    optional    string    body    **参数解释**：私网域名解析所使用的根域名的类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - private: 私网根域名。
    - public: 公网根域名。
    
    **默认取值**：private
  --loadbalancer.private_domain_name_enable
    optional    boolean    body    **参数解释**：是否启用私网域名解析。
    
    **约束限制**：不涉及
    
    **取值范围**：
    true：开启私网域名
    false：关闭私网域名
    
    **默认取值**：false
  --loadbalancer.public_dns_record_set_ttl
    optional    integer    body    **参数解释**：公网域名解析记录在本地DNS服务器的缓存超时时间，单位：秒。域名解析信息更新后，需要等待DNS服务器上的缓存超时才会生效。如果您的域名解析信息经常变更，建议TTL值设置相对小些，反之建议设置相对大些。
    
    **约束限制**：不涉及
    
    **取值范围**：1-2147483647
    
    **默认取值**：300
  --loadbalancer.public_dns_zone_name
    optional    string    body    **参数解释**：公网域名解析所使用的根域名。
    
    **约束限制**：
    - 公网域名解析只能选择公网类型的根域名。
    - 若启用公网域名解析（public_domain_name_enable=true），则公网根域名不能为空，且必须在云解析服务已注册。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.public_domain_name_enable
    optional    boolean    body    **参数解释**：是否启用公网域名解析。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：开启公网域名解析。
    - false：关闭公网域名解析。
    
    **默认取值**：false
```

## 请求示例

1. 执行 `hcloud ELB UpdateUserDefinedDomainConfig/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateUserDefinedDomainConfig/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "loadbalancer": {
      "private_dns_record_set_ttl": 1,
      "private_dns_zone_name": "value",
      "private_dns_zone_type": "value",
      "private_domain_name_enable": true,
      "public_dns_record_set_ttl": 1,
      "public_dns_zone_name": "value",
      "public_domain_name_enable": true
    }
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB UpdateUserDefinedDomainConfig/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancer.id
    string    **参数解释**：自定义域名解析配置ID。
  loadbalancer.vip_address
    string    **参数解释**：负载均衡器的IPv4虚拟IP地址。
  loadbalancer.ipv6_vip_address
    string    **参数解释**：双栈类型负载均衡器的IPv6地址。
    
    **约束限制**：[不支持IPv6，请勿使用。](tag:dt)
  loadbalancer.eips.[N].eip_id
    string    **参数解释**：弹性IP的ID。
    
    **取值范围**：不涉及
  loadbalancer.eips.[N].eip_address
    string    **参数解释**：弹性IP的IP地址。
    
    **取值范围**：不涉及
  loadbalancer.eips.[N].ip_version
    integer    **参数解释**：IP版本号。
    
    **取值范围**：
    - 4：表示IPv4地址。
    - 6：表示IPv6地址。
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancer.global_eips.[N].global_eip_id
    string    **参数解释**：global eip的ID。
    
    **取值范围**：不涉及
  loadbalancer.global_eips.[N].global_eip_address
    string    **参数解释**：global eip的ip地址。
    
    **取值范围**：不涉及
  loadbalancer.global_eips.[N].ip_version
    integer    **参数解释**：IP版本信息。
    
    **取值范围**：
    - 4，表示IPv4
    - 6，表示IPv6
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancer.public_domain_name_enable
    boolean    **参数解释**：是否配置公网域名。
    **取值范围**：
      true：开启公网域名
      false：关闭公网域名
  loadbalancer.public_dns_zone_name
    string    **参数解释**：公网域名所使用的zone名称。
    **约束限制**：
      公网域名只能使用公网类型的zone。
      当配置公网域名开关打开时，该字段不能置空。
      所填的公网zone必须在云解析服务已注册过。
  loadbalancer.public_domain_name
    string    **参数解释**：
      负载均衡实例的公网域名。
    **约束限制**：
      根据负载均衡实例id，局点id和zone信息以如下格式生成：
      {lb_id}.elb.{region_id}.{zone_name}
  loadbalancer.public_dns_record_set_ttl
    integer    参数解释:
      公网解析记录集超时时间。
      解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
      如果您的服务地址经常更换，建议TTL值设置相对小些，反之，建议设置相对大些。
    **取值范围**：
      1-2147483647
    **默认取值**：
      300
  loadbalancer.private_domain_name_enable
    boolean    **参数解释**：
      是否配置私网域名。
    **取值范围**：
      true：开启私网域名
      false：关闭私网域名
  loadbalancer.private_dns_zone_name
    string    **参数解释**：
      私网域名所使用的zone的名称。
    **约束限制**：
      私网域名既能使用公网zone，也能使用私网zone，zone的类型在private_dns_zone_type字段中指定。
      当配置私网域名开关打开时，该字段不能置空。
      所填的私网zone必须在云解析服务已注册过。
  loadbalancer.private_domain_name
    string    **参数解释**：负载均衡实例的私网域名。
    **约束限制**：
      根据负载均衡实例id，局点id和zone信息以如下格式生成：
      {lb_id}-internal.elb.{region_id}.{zone_name}
  loadbalancer.private_dns_zone_type
    string    **参数解释**：私网域名所使用的zone的类型。
    **约束限制**：不涉及
    **取值范围**：private public
    **默认取值**：private
  loadbalancer.private_dns_record_set_ttl
    integer    **参数解释**：
      私网解析记录集超时时间。
      解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
      如果您的服务地址经常更换，建议TTL值设置相对小些，反之，建议设置相对大些。
    **取值范围**：
      1-2147483647
    **默认取值**：
      300
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancer": {
    "eips": [
      {
        "eip_address": "10.83.50.35",
        "eip_id": "0e2749aa-15ca-4826-91e8-d944086b452f",
        "ip_version": 4
      }
    ],
    "global_eips": [],
    "id": "737b61b6-ff56-4112-a14a-c7abaa4e58bf",
    "ipv6_vip_address": null,
    "private_dns_record_set_ttl": 302,
    "private_dns_zone_name": "elb-lzs-test.",
    "private_dns_zone_type": "private",
    "private_domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf-internal.elb.elb-test",
    "private_domain_name_enable": true,
    "public_dns_record_set_ttl": 301,
    "public_dns_zone_name": "www.example.com.",
    "public_domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf.elb.cn-southwest-242.www.example.com",
    "public_domain_name_enable": true,
    "vip_address": "192.168.0.166"
  },
  "request_id": "2939b3e68e917cd11af436c6dfe3194d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
