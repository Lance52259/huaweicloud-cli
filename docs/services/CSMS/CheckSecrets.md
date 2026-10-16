# CheckSecrets

检测传入的凭据。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/secrets/checker/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data
    required    object    body    凭据检测对应的请求数据体。
  --type
    required    string    body    凭据检测类型。
```

## 请求示例

1. 执行 `hcloud CSMS CheckSecrets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS CheckSecrets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CSMS CheckSecrets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    凭据检测类型。
  data
    object    凭据检测对应的响应数据体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "this is a demo data",
  "type": "this is a demo type"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
