# ShowUserExecuteTestCaseInfo

查询时段内用例的执行情况

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/testcases/execute-info/statistic-by-user`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execute_end_time
    required    string    body    用例执行时间段截止
  --execute_start_time
    required    string    body    用例执行时间段开始
  --limit
    required    integer    body    每页显示的条目数量,最大支持100条
  --offset
    required    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于20000
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowUserExecuteTestCaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowUserExecuteTestCaseInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "execute_end_time": "2023-01-01T23:59:59+08:00",
    "execute_start_time": "2023-01-01T00:00:00+08:00",
    "limit": 10,
    "offset": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowUserExecuteTestCaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    起始记录数大于实际总条数时，值为0。
  values.[N].executor.id
    string    ID
  values.[N].executor.name
    string    名称
  values.[N].execute_count
    integer    执行用例数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 1,\n  \"values\": [\n    {\n      \"executor\": {\n        \"id\": \"id\",\n        \"name\": \"name\"\n      },\n      \"execute_count\": 10\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
