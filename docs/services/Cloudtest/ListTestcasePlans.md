# ListTestcasePlans

根据测试用例URI或用例编号查询测试用例对应的测试计划

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_uuid}}/branch/{{branch_uri}}/testcases/plans`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --branch_uri
    required    string    path    版本URI
  --project_uuid
    required    string    path    项目id
  --case_number_list.[N]
    optional    array<string>    body    测试用例编号（测试用例URI和编号填其中一个即可
  --case_uri_list.[N]
    optional    array<string>    body    测试用例URI（测试用例URI和编号填其中一个即可）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTestcasePlans --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTestcasePlans --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "case_number_list": [
      {}
    ],
    "case_uri_list": [
      {}
    ]
  },
  "path": {
    "branch_uri": "value",
    "project_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTestcasePlans --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].testcase_uri
    string    测试用例URI
  result.value.[N].testcase_number
    string    测试用例用例编号
  result.value.[N].plans.[N].uri
    string    测试计划URI
  result.value.[N].plans.[N].name
    string    测试计划名称
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "reason": "string",
    "total": 0,
    "value": [
      {
        "plans": {
          "name": "测试计划2",
          "uri": "v92s00010a8m3mis"
        },
        "testcase_number": "101",
        "testcase_uri": "v92s00010a8m2ieg"
      }
    ]
  },
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
