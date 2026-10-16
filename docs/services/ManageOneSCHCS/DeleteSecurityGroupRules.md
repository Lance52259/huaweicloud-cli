# DeleteSecurityGroupRules

删除安全组规则，一次最多支持删除50个安全组规则。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules/delete`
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
    required    string    body    云资源池 ID。
  --rule_ids.[N]
    required    array<string>    body    要删除的安全组规则ID列表，一次最多支持删除50个安全组规则。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS DeleteSecurityGroupRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS DeleteSecurityGroupRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "security_group_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS DeleteSecurityGroupRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "4724276009111655002"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
