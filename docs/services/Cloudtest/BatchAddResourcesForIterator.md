# BatchAddResourcesForIterator

向迭代中添加资源

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/iterators/{{iterator_id}}/testcases/batch-add`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --iterator_id
    required    string    path    迭代uri
  --add_to_iterator
    optional    boolean    body    是否将需求添加到测试计划（不传或者true添加需求到测试计划，false就不添加）
  --all_import
    optional    boolean    body    是否选择所有用例
  --feature_uri
    optional    string    body    按照目录引入用例
  --invert_simple_resourceinfo_list.[N].owner
    optional    string    body    资源责任人
  --invert_simple_resourceinfo_list.[N].resource_id
    optional    string    body    资源id
  --invert_simple_resourceinfo_list.[N].type
    optional    string    body    资源类型
  --is_all_issues
    optional    string    body    是否选择issues
  --iterator_uri
    optional    string    body    迭代uri
  --project_uuid
    optional    string    body    项目id
  --simple_resourceinfo_list.[N].owner
    optional    string    body    资源责任人
  --simple_resourceinfo_list.[N].resource_id
    optional    string    body    资源id
  --simple_resourceinfo_list.[N].type
    optional    string    body    资源类型
  --type
    optional    integer    body    资源类型, 对应serviceType
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest BatchAddResourcesForIterator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest BatchAddResourcesForIterator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_to_iterator": true,
    "all_import": true,
    "feature_uri": "0fzsjnjum2u",
    "invert_simple_resourceinfo_list": [
      {
        "owner": "sxxx",
        "resource_id": "0fzsjnjum2u",
        "type": "1"
      }
    ],
    "is_all_issues": "1",
    "iterator_uri": "0fzsjnjum2u",
    "project_uuid": "ab7e0beacc35468da8e265b43404296e",
    "simple_resourceinfo_list": [
      {
        "owner": "sxxx",
        "resource_id": "0fzsjnjum2u",
        "type": "1"
      }
    ],
    "type": 0
  },
  "path": {
    "iterator_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest BatchAddResourcesForIterator --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
