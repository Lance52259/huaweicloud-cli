# ShowTestCaseAndDefectInfo

查询用户用例关联缺陷的统计信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/testcases/defect-info/list-by-creation-time`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_testcase_end_time
    required    string    body    用例创建时间段截止
  --create_testcase_start_time
    required    string    body    用例创建时间段开始
  --limit
    required    integer    body    每页显示的条目数量,最大支持100条
  --offset
    required    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  --associate_defect_end_time
    optional    string    body    缺陷关联时间段截止
  --associate_defect_start_time
    optional    string    body    缺陷关联时间段开始
  --branch_id
    optional    string    body    分支ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowTestCaseAndDefectInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowTestCaseAndDefectInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associate_defect_end_time": "2023-01-01T23:59:59+08:00",
    "associate_defect_start_time": "2023-01-01T00:00:00+08:00",
    "branch_id": "v8140000ur3l895k",
    "create_testcase_end_time": "2023-01-01T23:59:59+08:00",
    "create_testcase_start_time": "2023-01-01T00:00:00+08:00",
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
hcloud Cloudtest ShowTestCaseAndDefectInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    起始记录数大于实际总条数时，值为0。
  values.[N].creator.id
    string    ID
  values.[N].creator.name
    string    名称
  values.[N].defect_count
    integer    缺陷数
  values.[N].defect_ids.[N]
    array<string>    缺陷ID
  values.[N].testcase_id
    string    用例ID
  values.[N].branch_id
    string    分支ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 1,\n  \"values\": [\n    {\n      \"creator\": {\n        \"id\": \"id\",\n        \"name\": \"name\"\n      },\n      \"defect_count\": 1,\n      \"defect_ids\": [\n        \"1001\"\n      ],\n      \"testcase_id\": \"v8120ur97un641hi\",\n      \"branch_id\": \"v8140000ur3l895k\"\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
