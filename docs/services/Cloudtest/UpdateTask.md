# UpdateTask

修改测试套件

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v4/{{project_uuid}}/tasks/{{task_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    path    项目id
  --task_uri
    required    string    path    测试套件uri
  --assign_case_uris.[N]
    optional    array<string>    body    任务关联用例uri数组，CloudDragon环境
  --case_operation_info.set_up_cases_info.[N].case_uri
    optional    string    body    用例URI
  --case_operation_info.set_up_cases_info.[N].is_available
    optional    boolean    body    是否可用
  --case_operation_info.tear_down_cases_info.[N].case_uri
    optional    string    body    用例URI
  --case_operation_info.tear_down_cases_info.[N].is_available
    optional    boolean    body    是否可用
  --case_operation_info.test_cases_info.[N].case_uri
    optional    string    body    用例URI
  --case_operation_info.test_cases_info.[N].is_available
    optional    boolean    body    是否可用
  --description
    optional    string    body    描述
  --execute_type
    optional    integer    body    执行类型（0：冒烟，1：定时）
  --execute_way
    optional    integer    body    执行方式 1：串行，2：并行
  --ext_param
    optional    string    body    扩展参数
  --is_async
    optional    boolean    body    是否异步
  --module_id
    optional    string    body    模块id
  --module_name
    optional    string    body    模块名称
  --name
    optional    string    body    名称
  --number
    optional    string    body    编号
  --only_update_status
    optional    boolean    body    是否只需要修改测试套状态
  --owner_id
    optional    string    body    处理人/责任人id
  --parent_uri
    optional    string    body    父任务uri
  --plan_end_timestamp
    optional    integer    body    计划结束时间戳，当传入-1时，时间置为空
  --plan_start_timestamp
    optional    integer    body    计划开始时间戳，当传入-1时，时间置为空
  --region
    optional    string    body    区域
  --release_dev
    optional    string    body    发布版本号
  --service_type
    optional    integer    body    服务类型0:功能测试 1:接口测试 11:性能测试
  --stage
    optional    string    body    测试阶段
  --status_code
    optional    integer    body    状态code
  --tags.[N]
    optional    array<string>    body    标记id
  --test_case_condition
    optional    string    body    动态任务用例过滤条件
  --uri
    optional    string    body    指定创建任务的uri
  --version_uri
    optional    string    body    分支/迭代uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assign_case_uris": [
      {}
    ],
    "case_operation_info": {
      "set_up_cases_info": [
        {
          "case_uri": "001rv9521lf1",
          "is_available": true
        }
      ],
      "tear_down_cases_info": [
        {
          "case_uri": "001rv9521lf1",
          "is_available": true
        }
      ],
      "test_cases_info": [
        {
          "case_uri": "001rv9521lf1",
          "is_available": true
        }
      ]
    },
    "description": "描述",
    "execute_type": 1,
    "execute_way": 1,
    "ext_param": "扩展参数",
    "is_async": true,
    "module_id": "hyuiugifdso",
    "module_name": "模块01",
    "name": "名称01",
    "number": "编号01",
    "only_update_status": true,
    "owner_id": "efdb403066474ab08836b9eaa23bca",
    "parent_uri": "00rt40cvpkq",
    "plan_end_timestamp": 1660617261016,
    "plan_start_timestamp": 1660617231016,
    "region": "cn-north-7",
    "release_dev": "版本号01",
    "service_type": 0,
    "stage": "alpha",
    "status_code": 1,
    "tags": [
      {}
    ],
    "test_case_condition": "[{\"fieldName\": \"autoType\", \"fieldValue\": \"0\", \"operator\": \"=\"}]",
    "uri": "uri",
    "version_uri": "912312pbu6aaf"
  },
  "path": {
    "project_uuid": "value",
    "task_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.value
    string    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
