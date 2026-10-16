# ShowDbObjectTemplateResult

对象选择（文件导入 - 获取导入结果）。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/db-object/template/result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --type
    required    string    query    导入的结果类型。取值：
    - detail：获取最新导入的文件与校验结果，上传后的文件若存在错误，会同时将错误原因标记在文件内。
    - synchronized：获取已同步的（已下发的）对象文件结果。
    - change: 获取新增和删除的对象结果（当再编辑时使用）
    - compare: 获取已导入的对比键文件结果。
    - compare_key_detail: 获取已导入的对比键校验结果，上传后的文件若存在错误，会同时将错误原因标记在文件内。
  --file_export_object_level
    optional    string    query    默认为空。当进行列加工导入时，查询列加工导入进度，取值column。
```

## 请求示例

1. 执行 `hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "file_export_object_level": "value",
    "type": "value"
  }
}
```

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10030008",
  "error_msg": "下载文件失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
