# CreateAgency

创建委托。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/agencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Agency”，该值不可修改。
  --metadata.name
    required    string    body    委托名称，固定值“cae_trust”，该值不可修改。
  --metadata.enum
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud CAE CreateAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE CreateAgency --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "metadata": {
      "enum": "value",
      "name": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
