# ShowConfigQuota

查询防火墙配额信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/cfw/{{fw_instance_id}}/quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --config_type
    required    string    query    **参数解释**：
    防火墙配额类型
    **约束限制**：
    不涉及
    **取值范围**：
      ACL：ACL规则配额
      DNS_DOMAIN_SET：网络域名组配额
      DOMAIN：域名组域名成员配额
      DOMAIN_DEVICE：域名设备配额
      DNS_DOMAIN_SET_PARSE_IP：网络域名组解析IP配额
      APPLICATION_DOMAIN_SET：应用域名组配额
      APPLICATION_DOMAIN_SET_ITEM：应用域名组域名成员配额
      APPLICATION_DOMAIN_SET_ITEM_DEVICE：应用域名组设备配额
      ADDR_SET：地址组配额
      ADDR_SET_ITEM：地址组IP地址成员配额
      ADDR_SET_ITEM_DEVICE：地址组IP地址设备配额
      SERV_SET：服务组配额
      SERV_SET_ITEM：服务组服务成员配额
      SERV_SET_ITEM_DEVICE：服务组服务设备配额
      BLACKLIST：黑名单配额
      WHITELIST：白名单配额
      PRIVATE_NETWORK_SEGMENT：私网网段配额
    **默认取值**：
    不涉及
  --set_id
    optional    string    query    **参数解释**：
    组Id，查询IP地址组地址成员配额，域名组域名成员配额，服务组服务成员配额时必传，地址组id，可通过查询地址组列表接口查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得，域名组id，可通过查询域名组列表接口查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得，服务组id，可通过获取服务组列表接口查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ShowConfigQuota --cli-profile=profileName --project_id=value --fw_instance_id=value --config_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.item_info.max_quota
    integer    **参数解释**：
    最大配额
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.item_info.used_quota
    integer    **参数解释**：
    已使用配额
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.item_info.extras_info.{*}
    string    **参数解释**：
    额外参数，ACL和网络域名使用
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.max_quota
    integer    **参数解释**：
    防火墙成员最大配额
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.quota_type
    string    **参数解释**：
    防火墙成员配额类型
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.used_quota
    integer    **参数解释**：
    已使用配额
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "item_info": {
      "max_quota": 30001,
      "used_quota": 97
    },
    "max_quota": 3801,
    "quota_type": "ADDR_SET",
    "used_quota": 4
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
