# DeleteTestsuiteInfosUsing

根据任务Id列表批量删除任务

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`DELETE /v1/projects/{{service_id}}/testsuite`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --planId
    optional    string    body    测试计划id
  --taskIds.[N]
    optional    array<string>    body    任务id列表信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest DeleteTestsuiteInfosUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest DeleteTestsuiteInfosUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "planId": "string",
    "taskIds": [
      {}
    ]
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest DeleteTestsuiteInfosUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"status\": \"ok\",\n\t\"result\": \"64751a3478a74f46a688c801a81ab29e\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
