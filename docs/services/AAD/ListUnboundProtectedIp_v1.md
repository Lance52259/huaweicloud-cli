# ListUnboundProtectedIp

查询可绑定的防护对象列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/cnad/packages/{{package_id}}/unbound-protected-ips`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --package_id
    required    string    path    实例id
  --limit
    optional    integer    query    每页显示的条目数量,默认值:2000
  --offset
    optional    integer    query    开始查询的偏移量,默认值:0
```

## 请求示例

```bash
hcloud AAD ListUnboundProtectedIp/v1 --cli-profile=profileName --package_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  ips.[N].id
    string    防护IP的Id
  ips.[N].ip
    string    防护IP
  ips.[N].type
    string    类型。VPN：VPN；NAT：NAT；VIP：VIP；CCI：CCI；EIP：弹性公网IP；ELB：弹性负载均衡；REROUTING_IP：REROUTING_IP；SubEni：SubEni；NetInterFace：NetInterFace；
  ips.[N].name
    string    名字
  ips.[N].status
    integer    状态：0 - 正常， 1 - 清洗中， 2 - 黑洞中
  ips.[N].status_detail.block_time
    integer    封堵时间
  ips.[N].status_detail.unblock_time
    integer    解封时间
  ips.[N].policy_name
    string    策略名
  ips.[N].region
    string    所属region
  ips.[N].package_id
    string    实例id
  ips.[N].package_name
    string    实例名
  ips.[N].tags
    string    TMS标签
  ips.[N].tag
    string    本地标签
  ips.[N].is_resale
    boolean    默认false，表示是否转售版的IP，不需要展示策略和报表
  ips.[N].package_version
    string    package_version。cnad_pro：专业版；cnad_ip：标准版；cnad_ep：铂金版；cnad_full_high：全力防高级版；cnad_vic：按需版；cnad_intl_ep：国际站铂金版
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ips": [
    {
      "id": "2b93b3ed-7aed-4b73-be77-d04318cbda5e",
      "ip": "100.85.112.111",
      "is_resale": false,
      "tags": "{}",
      "type": "EIP"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
