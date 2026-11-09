# ShowTestCaseDetailV2

通过用例编号获取测试用例详情

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{project_id}}/testcase`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --testcase_number
    required    string    query    用例编号，长度为[3-128]位字符
```

## 请求示例

```bash
hcloud Cloudtest ShowTestCaseDetailV2 --cli-profile=profileName --project_id=value --testcase_number=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  testcase_id
    string    测试用例唯一标识
  project_id
    string    软开云项目唯一标识
  service_id
    integer    注册测试类型服务接口返回的服务id
  name
    string    测试用例名称
  testcase_number
    string    测试用例编号
  rank_id
    integer    测试用例等级
  status_id
    string    测试用例状态
  assigned_user.id
    string    id信息
  assigned_user.name
    string    名称信息
  execute_count
    integer    测试用例执行次数
  result_id
    string    测试用例执行结果
  extend_info.author.id
    string    id信息
  extend_info.author.name
    string    名称信息
  extend_info.author.time
    string    时间信息
  extend_info.updator.id
    string    id信息
  extend_info.updator.name
    string    名称信息
  extend_info.updator.time
    string    时间信息
  extend_info.domain.id
    string    id信息
  extend_info.domain.name
    string    名称信息
  extend_info.description
    string    描述信息
  extend_info.preparation
    string    前置条件
  extend_info.steps.[N].expect_result
    string    测试用例预期结果信息，长度为[0-500]位字符
  extend_info.steps.[N].test_step
    string    测试步骤描述信息，长度为[0-500]位字符
  extend_info.label_list.[N].id
    string    id信息
  extend_info.label_list.[N].name
    string    名称信息
  extend_info.defect_list.[N].id
    string    id信息
  extend_info.defect_list.[N].name
    string    名称信息
  extend_info.module.id
    string    id信息
  extend_info.module.name
    string    名称信息
  extend_info.issue.id
    string    id信息
  extend_info.issue.name
    string    名称信息
  extend_info.test_version_id
    string    测试版本号
  extend_info.fixed_version.id
    string    id信息
  extend_info.fixed_version.name
    string    名称信息
  error_code
    string    接口调用失败错误码
  error_msg
    string    接口调用失败错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "CLOUDTEST.00XXXXXX",
  "error_msg": "返回的错误信息",
  "execute_count": 4,
  "name": "某个测试用例",
  "project_id": 2394921,
  "rank_id": 1,
  "result_id": 0,
  "service_id": 13,
  "status_id": 1,
  "testcase_id": "某个服务的名称",
  "testcase_number": 1234
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
