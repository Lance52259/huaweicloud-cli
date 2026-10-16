# ImportResourcePackage

API 导入资源包文件

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/resource-package/api-import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --access_code
    required    string    formData    提取码
  --file
    required    file    formData    资源包文件
  --import_strategy
    required    string    formData    导入策略replace|addNew
```

## 请求示例

1. 执行 `hcloud DataArtsInsight ImportResourcePackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ImportResourcePackage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "access_code": "value",
    "file": "path/to/file",
    "import_strategy": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight ImportResourcePackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "b8913c92-dd4c-4721-b8fd-a72af3945b61"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
