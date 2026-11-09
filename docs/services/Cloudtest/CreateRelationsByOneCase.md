# CreateRelationsByOneCase

添加一个用例和多个需求/缺陷关联关系

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /testrelation/v4/testcases/{{case_id}}/relations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --case_id
    required    string    path    用例uri
  --add_to_iterator
    optional    boolean    body    是否将需求添加到迭代
  --project_uuid
    optional    string    body    项目id
  --relations.[N].association_number
    optional    string    body    关联资源编号
  --relations.[N].dr_number
    optional    string    body    需求id
  --relations.[N].region
    optional    string    body    逻辑region，外部使用公有云实际区域，内部使用默认值
  --relations.[N].relate_type
    optional    string    body    资源类型
  --relations.[N].resource_type
    optional    string    body    资源类型
  --relations.[N].source_system
    optional    string    body    来源系统
  --relations.[N].test_case_uri
    optional    string    body    用例uri
  --task_uri
    optional    string    body    测试套id
  --tracker_id
    optional    string    body    工作项类型id
  --version_uri
    optional    string    body    版本uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateRelationsByOneCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateRelationsByOneCase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_to_iterator": true,
    "project_uuid": "223685eqweqwe1112w",
    "relations": [
      {
        "association_number": "223685",
        "dr_number": "3325606",
        "region": "szv",
        "relate_type": "bug/requirement",
        "resource_type": "testcase/testitem",
        "source_system": "vision",
        "test_case_uri": "223685"
      }
    ],
    "task_uri": "59281152185",
    "tracker_id": "1",
    "version_uri": "932opbu6aaf"
  },
  "path": {
    "case_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateRelationsByOneCase --cli-profile=profileName --cli-jsonInput=request.json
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
