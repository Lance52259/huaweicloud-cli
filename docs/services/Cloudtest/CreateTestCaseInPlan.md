# CreateTestCaseInPlan

计划中批量添加测试用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{project_id}}/plans/{{plan_id}}/testcases/batch-add`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    计划唯一标识，长度11-34位字符
  --service_id
    required    integer    body    注册测试类型服务接口返回的服务id
  --testcase_id_list.[N]
    required    array<string>    body    计划下包含的用例个数，数组长度小于50个，只能包含一种测试类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateTestCaseInPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateTestCaseInPlan --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "service_id": 0,
    "testcase_id_list": [
      {}
    ]
  },
  "path": {
    "plan_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateTestCaseInPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
