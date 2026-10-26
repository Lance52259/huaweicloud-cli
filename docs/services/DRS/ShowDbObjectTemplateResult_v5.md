# ShowDbObjectTemplateResult

对象选择（文件导入 - 获取导入结果）。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/db-object/template/result`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
