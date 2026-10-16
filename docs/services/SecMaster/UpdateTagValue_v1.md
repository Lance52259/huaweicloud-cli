# UpdateTagValue

更新标签值

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/{{key}}/tags/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    标签键
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型
  --new_value
    required    string    body    新标签值
  --old_value
    required    string    body    原标签值
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateTagValue/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateTagValue/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "new_value": "value",
    "old_value": "value"
  },
  "path": {
    "key": "value",
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud SecMaster UpdateTagValue/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
