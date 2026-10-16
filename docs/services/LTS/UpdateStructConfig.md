# UpdateStructConfig

该接口通过结构化模板修改结构化配置

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/lts/struct/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    body    日志组ID，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --log_stream_id
    required    string    body    日志流ID，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --template_id
    required    string    body    所用模板id。当使用系统模板时，当前属性可以为空
  --template_name
    required    string    body    所用模板名称，会对模板名称及id进行校验
  --template_type
    required    string    body    所用模板类型，分为built_in及custom两种类型，对应系统模板和自定义模板，系统模板分为CTS，VPC和ELB三种。
```

## 请求示例

1. 执行 `hcloud LTS UpdateStructConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateStructConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "template_id": "value",
    "template_name": "value",
    "template_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS UpdateStructConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
""
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.2014",
  "error_msg": "Failed to create struct config."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2016",
  "error_msg": "Failed to update struct config"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
