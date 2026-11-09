# UpdateStructConfig

该接口通过结构化模板修改结构化配置

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/lts/struct/template`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud LTS UpdateStructConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateStructConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "log_group_id": "a520d104-1d05-493f-8ab1-edd01db848f0",
    "log_stream_id": "11061260-96cf-4dab-a7a3-ea0d7944b55b",
    "template_id": "3927291c-6fef-4fa6-9515-xxxxxxxxxxxx",
    "template_name": "value",
    "template_type": "custom"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS UpdateStructConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
