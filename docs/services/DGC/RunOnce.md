# RunOnce

立即执行作业

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/jobs/{{job_name}}/run-immediate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --job_name
    required    string    path    作业名称.
  --jobParams.[N].name
    optional    string    body    参数名称，只能包含英文字母、数字、中划线和下划线。
  --jobParams.[N].type
    optional    string    body    参数类型
  --jobParams.[N].value
    optional    string    body    参数值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DGC RunOnce --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC RunOnce --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobParams": [
      {
        "name": "string",
        "type": "procedure",
        "value": "string"
      }
    ]
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DGC RunOnce --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceId
    integer    作业实例id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
