# DeleteRelationsByOneCase

删除一个用例和多个需求/缺陷关联关系

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`DELETE /testrelation/v4/testcases/{{case_id}}/relations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --case_id
    required    string    path    用例id
  --project_uuid
    optional    string    body    项目id
  --relate_type
    optional    string    body    关联关系类型
  --version_uri
    optional    string    body    版本uri
  --work_item_ids.[N]
    optional    array<string>    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest DeleteRelationsByOneCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest DeleteRelationsByOneCase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "project_uuid": "223685eqweqwe1112w",
    "relate_type": "bug/requirement",
    "version_uri": "932opbu6aaf",
    "work_item_ids": [
      {}
    ]
  },
  "path": {
    "case_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest DeleteRelationsByOneCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error;
  result.value
    string    ok
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "value": "string"
  },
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
