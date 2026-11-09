# BatchAddCaseResultInTask

在任务下批量设置用例结果

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/versions/{{version_uri}}/task/testcases/results`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_uri
    required    string    path    版本URI
  --isAsyn
    optional    boolean    body    是否异步执行
  --result.description
    optional    string    body    描述
  --result.name
    optional    string    body    结果名字
  --result.preparation
    optional    string    body    前置条件
  --result.release_dev
    optional    string    body    版本号
  --result.result
    optional    string    body    用例结果
  --result.status
    optional    string    body    任务状态
  --result.steps.[N].actual_result
    optional    string    body    步骤实际结果
  --result.steps.[N].expect_result
    optional    string    body    步骤期望结果
  --result.steps.[N].result
    optional    string    body    步骤结果值
  --result.steps.[N].test_step
    optional    string    body    用例操作步骤
  --result.task_result_uri
    optional    string    body    测试套结果URI
  --result.task_uri
    optional    string    body    任务URI
  --result.uri
    optional    string    body    主键
  --task_result_uri
    optional    string    body    测试套结果URI
  --task_uri
    optional    string    body    任务uri
  --test_case_uris.[N]
    optional    array<string>    body    用例uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest BatchAddCaseResultInTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest BatchAddCaseResultInTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "isAsyn": true,
    "result": {
      "description": "描述",
      "name": "样例测试用例 Result2022-04-15",
      "preparation": "前置条件",
      "release_dev": "1.0.1",
      "result": "0",
      "status": "1",
      "steps": [
        {
          "actual_result": "0",
          "expect_result": "2",
          "result": "1",
          "test_step": "用例操作步骤"
        }
      ],
      "task_result_uri": "v9040000tng5selo",
      "task_uri": "v9040000tnlrtsli",
      "uri": "v9040000tl04ks4b"
    },
    "task_result_uri": "v9040000tng5selo",
    "task_uri": "00atbksgsn5",
    "test_case_uris": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "version_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest BatchAddCaseResultInTask --cli-profile=profileName --cli-jsonInput=request.json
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
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
