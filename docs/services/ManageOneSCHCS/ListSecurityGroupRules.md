# ListSecurityGroupRules

查询安全组规则列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --security_group_id
    required    string    path    安全组ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --limit
    optional    string    query    每页显示的条目数量，取值必须是正整数。
  --start
    optional    string    query    查询起始位置，取值必须是非负整数。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListSecurityGroupRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListSecurityGroupRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "security_group_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListSecurityGroupRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group_rules": [
    {
      "direction": "0",
      "from_port": "15",
      "ip_protocol": "udp",
      "ip_ranges": "",
      "ip_version": "4",
      "rules_id": "4",
      "security_group_id": "1000000000000000090",
      "to_port": "20"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
