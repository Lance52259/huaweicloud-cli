# CreatePlan

项目下创建计划

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{project_id}}/plans`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    计划名称
  --service_id_list.[N]
    required    array<integer>    body    计划下包含的用例类型，数组长度小于10个
  --assigned_id
    optional    string    body    处理者id，不填时默认使用当前用户
  --plan_cycle.end_date
    optional    string    body    计划结束时间，要求用UTC时间表示。如2020-03-31
  --plan_cycle.start_date
    optional    string    body    计划开始时间，要求用UTC时间表示。如2020-03-04
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreatePlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreatePlan --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assigned_id": "string",
    "name": "string",
    "plan_cycle": {
      "end_date": "string",
      "start_date": "string"
    },
    "service_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreatePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  plan_id
    string    接口调用成功返回的计划id
  error_code
    string    接口调用成功不返回，调用失败错误码
  error_msg
    string    接口调用成功不返回，调用失败错误信息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "error_code": "CLOUDTEST.00XXXXXX",
  "error_msg": "返回的错误信息",
  "plan_id": "b66aab5469cc4ab39b0dda8e644a42a4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
