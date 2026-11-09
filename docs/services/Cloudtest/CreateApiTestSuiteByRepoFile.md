# CreateApiTestSuiteByRepoFile

通过导入仓库中的文件生成接口测试套

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{project_id}}/repository/testsuites`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_path
    required    string    body    仓库中yaml或json文件的相对路径，仅支持swagger 2.0版本的yaml和json文件
  --repository_branch
    required    string    body    仓库分支
  --repository_id
    required    string    body    仓库id
  --testsuite_name
    required    string    body    要生成的测试套名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateApiTestSuiteByRepoFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateApiTestSuiteByRepoFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "file_path": "apitest.yaml",
    "repository_branch": "master",
    "repository_id": "c6e523c5a74c4b73bfa86487b7eaad35",
    "testsuite_name": "test"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateApiTestSuiteByRepoFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  testsuite_id
    string    生成的测试套的id
  testcase_ids.[N]
    array<string>    生成的测试用例id列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "testcase_ids": [
    "5309b33ee90940aeb81cab4cd7087952"
  ],
  "testsuite_id": "462c46390b1a4f6da337305f8a0cd9c1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APITEST.00XXXXXX",
  "error_detail": [
    {
      "aw_name": "getServiceInfo",
      "case_name": "getServiceInfo",
      "fail_content": "getServiceInfo",
      "fail_keys": "swagger接口或者关键字不存在",
      "fail_source": "swagger接口、关键字",
      "stage": "测试步骤"
    }
  ],
  "error_msg": "返回的错误信息"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
