# ImportResource

导入文件

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ies/import/{{resource}}`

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
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --resource
    required    string    path    资源名称
  --business_id
    optional    string    query    业务id,比如问答模板时传入skill_id
  --file
    optional    file    formData    导入文件
```

## 请求示例

1. 执行 `hcloud MetaStudio ImportResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ImportResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "resource": "value"
  },
  "query": {
    "business_id": "value"
  }
}
```

```bash
hcloud MetaStudio ImportResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  value
    string    返回结果
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "value": "be0821bdf8d04949bf4c9852fa87c590"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
