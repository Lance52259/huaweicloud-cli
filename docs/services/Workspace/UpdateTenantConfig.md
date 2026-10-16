# UpdateTenantConfig

租户个性配置修改。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/tenant-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_config.id
    optional    string    body    功能配置id。
  --function_config.name
    optional    string    body    功能配置名称。
  --function_config.status
    optional    string    body    功能配置开关的状态，表示开启还是关闭 ON/OFF。 - ON： 开启该功能 - OFF： 关闭该功能。
  --function_config.values.[N].key
    optional    string    body    配置项的键。
  --function_config.values.[N].value
    optional    string    body    配置项对应的值。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateTenantConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateTenantConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "function_config": {
      "id": "value",
      "name": "value",
      "status": "value",
      "values": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateTenantConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
