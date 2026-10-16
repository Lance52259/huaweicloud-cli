# DeleteIpBlacklist

删除流量过滤功能下已经导入的IP黑名单，指定生效范围进行删除。 标准版的墙只会存在生效范围为EIP的IP黑名单，专业版的墙会存在生效范围为EIP和NAT的IP黑名单。

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/ptf/ip-blacklist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --effect_scope.[N]
    optional    array<integer>    body    指定生效范围，1指定生效范围为EIP进行删除,2指定生效范围为NAT进行删除，1,2生效范围为EIP和NAT进行删除
```

## 请求示例

1. 执行 `hcloud CFW DeleteIpBlacklist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW DeleteIpBlacklist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "effect_scope": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW DeleteIpBlacklist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
