# UpdateTestCase

更新自定义测试服务类型用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v1/projects/{{project_id}}/testcases/{{testcase_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --testcase_id
    required    string    path    测试用例唯一标识，固定长度32位字符
  --name
    required    string    body    页面上显示的用例名称，长度为[3-128]位字符
  --service_id
    required    integer    body    注册测试类型服务接口返回的服务id，取值范围为10-9999
  --extend_info.assigned_id
    optional    string    body    处理者id信息，固定长度32位字符
  --extend_info.defect_id_list.[N]
    optional    array<string>    body    缺陷id信息，数组长度小于50个
  --extend_info.description
    optional    string    body    测试用例描述信息，长度为[0-500]位字符
  --extend_info.fix_version_id
    optional    string    body    迭代号，长度为[0-32]位字符
  --extend_info.issue_id
    optional    string    body    用例关联的需求id信息，长度为[0-32]位字符
  --extend_info.label_list.[N]
    optional    array<string>    body    标签名称列表，数组长度小于25
  --extend_info.module_id
    optional    string    body    模块号，长度为[0-32]位字符
  --extend_info.preparation
    optional    string    body    执行该测试用例时需要满足的前置条件，长度为[0-500]位字符
  --extend_info.status_id
    optional    string    body    测试用例状态信息，（0-新建，5-设计中，6-测试中，7-完成）
  --extend_info.steps.[N].expect_result
    optional    string    body    测试用例预期结果信息，长度为[0-500]位字符
  --extend_info.steps.[N].test_step
    optional    string    body    测试步骤描述信息，长度为[0-500]位字符
  --extend_info.test_version_id
    optional    string    body    测试版本号，长度为[0-10]位字符
  --rank_id
    optional    string    body    测试用例等级，可选值为[0,1,2,3,4]，不填时默认为2
  --testcase_number
    optional    string    body    用例编号，不填该值时会自动生成，长度为[3-128]位字符
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateTestCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateTestCase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extend_info": {
      "assigned_id": "b66aab5469cc416hestdda8e644a42a4",
      "defect_id_list": [
        {}
      ],
      "description": "这是一条描述信息",
      "fix_version_id": 1234,
      "issue_id": "b66aab5469cc4ab39b0dda8e644a42a4",
      "label_list": [
        {}
      ],
      "module_id": "b66aab5469cc4ab39b0dda8e644a42a4",
      "preparation": "string",
      "status_id": "string",
      "steps": [
        {
          "expect_result": "string",
          "test_step": "string"
        }
      ],
      "test_version_id": "1.1.0.1"
    },
    "name": "testcase",
    "rank_id": "string",
    "service_id": 13,
    "testcase_number": 191
  },
  "path": {
    "project_id": "value",
    "testcase_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateTestCase --cli-profile=profileName --cli-jsonInput=request.json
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
