# AddIssuesToIterator

向迭代中添加需求

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_uuid}}/iterators/{{iterator_uri}}/issues`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --iterator_uri
    required    string    path    迭代uri
  --project_uuid
    required    string    path    项目id
  --workitem_list.[N].has_child
    required    boolean    body    是否有子需求
  --workitem_list.[N].is_open
    required    boolean    body    是否展开
  --workitem_list.[N].work_item_id
    required    string    body    工作项编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest AddIssuesToIterator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest AddIssuesToIterator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "workitem_list": [
      {
        "has_child": false,
        "is_open": false,
        "work_item_id": "2356888"
      }
    ]
  },
  "path": {
    "iterator_uri": "value",
    "project_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest AddIssuesToIterator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.value
    string    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
