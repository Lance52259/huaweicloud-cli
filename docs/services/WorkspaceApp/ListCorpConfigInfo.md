# ListCorpConfigInfo

配置加载顺序： 查询企业级配置--> 查不到则赋默认阿波罗配置--> 阿波罗没有则不返回。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/bundles/batch-query-config-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --items.[N]
    required    array<string>    body    查询企业配置请求的key。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListCorpConfigInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListCorpConfigInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListCorpConfigInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_infos.[N].config_key
    string    查询的配置configKey。
  config_infos.[N].config_value
    string    根据configKey查到的configValue。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_infos": [
    {
      "config_key": "165454xx5845",
      "config_value": "165454xx5845"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
