# ListProtectedIp

查询防护对象列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/cnad/protected-ips`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ip
    optional    string    query    防护ip
  --limit
    optional    integer    query    每页显示的条目数量,默认值:2000
  --offset
    optional    integer    query    开始查询的偏移量,默认值:0
  --package_id
    optional    string    query    实例id
  --policy_id
    optional    string    query    策略id
  --tag
    optional    string    query    本地标签
```

## 请求示例

1. 执行 `hcloud AAD ListProtectedIp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListProtectedIp/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "ip": "value",
    "limit": 1,
    "offset": 1,
    "package_id": "value",
    "policy_id": "value",
    "tag": "value"
  }
}
```

```bash
hcloud AAD ListProtectedIp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].id
    string    防护IP的Id
  items.[N].ip
    string    防护IP
  items.[N].type
    string    类型。VPN：VPN；NAT：NAT；VIP：VIP；CCI：CCI；EIP：弹性公网IP；ELB：弹性负载均衡；REROUTING_IP：REROUTING_IP；SubEni：SubEni；NetInterFace：NetInterFace；
  items.[N].name
    string    名字
  items.[N].status
    integer    状态：0 - 正常， 1 - 清洗中， 2 - 黑洞中
  items.[N].status_detail.block_time
    integer    封堵时间
  items.[N].status_detail.unblock_time
    integer    解封时间
  items.[N].policy_name
    string    策略名
  items.[N].region
    string    所属region
  items.[N].package_id
    string    实例id
  items.[N].package_name
    string    实例名
  items.[N].tags
    string    TMS标签
  items.[N].tag
    string    本地标签
  items.[N].is_resale
    boolean    默认false，表示是否转售版的IP，不需要展示策略和报表
  items.[N].package_version
    string    package_version。cnad_pro：专业版；cnad_ip：标准版；cnad_ep：铂金版；cnad_full_high：全力防高级版；cnad_vic：按需版；cnad_intl_ep：国际站铂金版
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "id": "7f0e3af2-455a-4a47-b95c-49137794f0c5",
      "ip": "100.85.222.60",
      "is_resale": false,
      "package_id": "17f8f630-0714-4b3a-aedf-3983d7b98124",
      "package_name": "kxnkxn99",
      "package_version": "cnad_ip",
      "policy_name": "tesy",
      "region": "cn-north-7",
      "status": 0,
      "type": "EIP"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
