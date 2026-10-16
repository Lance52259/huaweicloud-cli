# DebugCaseSync

调试用例

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/test-suites/{{test_suite_id}}/cases/{{case_id}}/debug`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_id
    required    string    path    用例id
  --test_suite_id
    required    integer    path    测试工程id
  --cluster_id
    required    integer    body    资源组id
  --cluster_type
    required    string    body    资源组类型（共享资源组：shared-cluster-internet；私有资源组：private-cluster）
  --status
    required    integer    body    状态（9：启动调试）
  --type
    required    integer    body    固定值1，表示任务类型
  --without_package
    required    integer    body    套餐包VUM不足的情况下用户选择是不是要走按需计费模式（当前版本固定值：0）
```

## 请求示例

1. 执行 `hcloud CPTS DebugCaseSync --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS DebugCaseSync --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": 1,
    "cluster_type": "value",
    "status": 1,
    "type": 1,
    "without_package": 1
  },
  "path": {
    "case_id": "value",
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS DebugCaseSync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    状态码
  message
    string    描述
  extend
    string    扩展信息
  result.author
    string    调试任务发起人
  result.cases.[N].createTime
    string    调试用例创建时间
  result.cases.[N].error
    string    调试用例错误信息
  result.cases.[N].execFinish
    string    调试用例执行完成时间
  result.cases.[N].execStart
    string    调试用例开始执行时间
  result.cases.[N].fullUri
    string    调试用例完整URI
  result.cases.[N].id
    integer    调试用例ID
  result.cases.[N].name
    string    调试用例名
  result.cases.[N].result
    string    调试用例结果
  result.cases.[N].taskId
    string    调试任务ID
  result.cases.[N].updateTime
    string    调试用例更新时间
  result.cases.[N].uri
    string    调试用例URI
  result.createTime
    string    调试任务创建时间
  result.errorInfo
    string    调试任务的错误信息
  result.groupName
    string    调试任务所属测试资源组
  result.projectId
    string    调试任务所属项目ID
  result.region
    string    调试任务所属局点
  result.requestData
    string    调试任务的下发数据
  result.scriptType
    string    调试任务脚本类型
  result.state
    string    调试任务的状态
  result.taskId
    string    调试任务ID
  result.taskName
    string    调试任务名称
  result.taskType
    string    调试任务类型
  result.testSuiteId
    string    调试任务工程ID
  result.updateTime
    string    调试任务更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "author": "52b5a18ae29f4d548241a4a248b91ed1",
    "cases": [
      {
        "createTime": "2023-11-14T11:25:34.861+00:00",
        "error": null,
        "execFinish": null,
        "execStart": null,
        "fullUri": 45793,
        "id": 2965,
        "name": "新建用例",
        "result": null,
        "taskId": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
        "updateTime": "2023-11-14T11:25:34.861+00:00",
        "uri": 45793
      }
    ],
    "createTime": "2023-11-14T11:25:34.868+00:00",
    "errorInfo": null,
    "groupName": 0,
    "projectId": "545b13e441bd4b879dbd4778f18a5f34",
    "region": "roma-dev-2-x86",
    "requestData": {
      "bodyFileLinks": [],
      "case_id": "45793",
      "domainId": "f15f785682b84e0ead429a6b3c7523d4",
      "domain_bind_rel": [
        {
          "domain": "www.baidu.com",
          "ips": [
            "71.160.79.104"
          ]
        }
      ],
      "enable_full_link": false,
      "pluginPath": "https://perftest-bucket.obsv3.roma-dev-2-x86.romadev2x86.ext.domain-example.com:443/roma-dev-2-x86/cpts-build/f15f785682b84e0ead429a6b3c7523d4/43037/0/case_45793_35ebdcbc3e2a08c200db0bf75b2964c38aac9f4a2ef018af98edb8101c92ea4c.so?AWSAccessKeyId=AJIRTGGBKOHWZAHTLZHA\u0026Expires=1700565934\u0026Signature=nqBIWmneyZ74HwTVaLzJ3efIHUE%3D",
      "regionId": "roma-dev-2-x86",
      "vars": []
    },
    "scriptType": "GO",
    "state": "NEW",
    "taskId": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
    "taskName": "新建一个名为1699961134用例",
    "taskType": "CPTS",
    "testSuiteId": 43037,
    "updateTime": "2023-11-14T11:25:34.868+00:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
