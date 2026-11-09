# UpdateTestCaseResult

批量更新测试用例结果

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{project_id}}/testcases/result`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execute_list.[N].end_time
    required    integer    body    用例结束执行的时间戳，在执行结束时该字段必传
  --execute_list.[N].execute_id
    required    string    body    注册服务执行id，该值不允许重复，不超过32位字符
  --execute_list.[N].result_id
    required    string    body    测试用例结果，（0-成功，1-失败，5-执行中，6-停止）
  --execute_list.[N].testcase_id
    required    string    body    测试用例唯一标识，列表中不允许存在重复的id，固定长度32位字符
  --service_id
    required    integer    body    注册测试类型服务接口返回的服务id
  --execute_list.[N].description
    optional    string    body    用于记录该次结果执行的备注信息
  --execute_list.[N].duration
    optional    integer    body    执行用例持续时长ms，更新状态时改字段必传
  --plan_id
    optional    string    body    测试计划id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateTestCaseResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateTestCaseResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "execute_list": [
      {
        "description": "这是一条备注信息",
        "duration": 0,
        "end_time": "2020-06-23T18:11:54Z",
        "execute_id": "efdb403066474ab08836b9eeaaa23bca",
        "result_id": "string",
        "testcase_id": "b66aab5469cc4ab39b0dda8e644a42a4"
      }
    ],
    "plan_id": "v9050000uprjnpm9",
    "service_id": 13
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateTestCaseResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 204）字段：

```text
  error_code
    string    接口调用失败错误码
  error_msg
    string    接口调用失败错误信息
  error_detail.failed.[N].error_code
    string    失败错误码
  error_detail.failed.[N].error_msg
    string    失败错误信息
  error_detail.failed.[N].testcase_id
    string    失败资源信息
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
