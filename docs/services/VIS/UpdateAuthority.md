# UpdateAuthority

此接口用于用户更新桶授权：授权和取消授权。授权时，operation设置为"ON"，取消授权时，operation设置为"OFF"。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/buckets/authority`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    optional    string    body    桶名称
  --operation
    optional    string    body    表示授权还是取消授权的动作，ON表示授权，OFF表示取消授权
```

## 请求示例

1. 执行 `hcloud VIS UpdateAuthority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateAuthority --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket": "value",
    "operation": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VIS UpdateAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
