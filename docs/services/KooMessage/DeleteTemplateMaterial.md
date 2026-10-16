# DeleteTemplateMaterial

根据用户提供的模板ID，删除模板素材。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/template-materials/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --material_ids.[N]
    required    array<string>    body    模板素材ID。
```

## 请求示例

1. 执行 `hcloud KooMessage DeleteTemplateMaterial --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage DeleteTemplateMaterial --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "material_ids": [
      {}
    ]
  }
}
```

```bash
hcloud KooMessage DeleteTemplateMaterial --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  message
    string    响应消息。
  data
    object    固定为null
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
