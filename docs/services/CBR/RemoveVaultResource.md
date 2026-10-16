# RemoveVaultResource

移除存储库中的资源，若移除资源，将一并删除该资源在存储库中的备份。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/{{vault_id}}/removeresources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    存储库ID
  --resource_ids.[N]
    required    array<string>    body    要移除的资源ID列表
    最小长度：1
    最大长度：256
```

## 请求示例

1. 执行 `hcloud CBR RemoveVaultResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR RemoveVaultResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR RemoveVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  remove_resource_ids.[N]
    array<string>    移除的资源ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "remove_resource_ids": [
    "97595625-198e-4e4d-879b-9d53f68ba551"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
