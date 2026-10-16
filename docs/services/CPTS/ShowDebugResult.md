# ShowDebugResult

查询调试结果

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/debug/tasks/batch-get`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --values.[N]
    optional    array<string>    body    任务ID列表
```

## 请求示例

1. 执行 `hcloud CPTS ShowDebugResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS ShowDebugResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "values": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS ShowDebugResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    任务创建时间
  update_time
    string    任务更新时间
  task_id
    string    任务ID
  task_type
    string    任务类型
  script_type
    string    脚本类型
  task_name
    string    任务名
  group_name
    string    测试资源组名
  region
    string    局点信息
  project_id
    string    项目ID
  test_suite_id
    string    工程ID
  error_info
    string    错误信息
  author
    string    发起人
  state
    string    任务状态
  request_data
    string    下发信息
  cases.[N].name
    string    用例名
  cases.[N].task_id
    string    任务ID
  cases.[N].result
    string    用例调试结果
  cases.[N].error
    string    用例错误信息
  cases.[N].uri
    string    用例地址
  cases.[N].exec_start
    string    用例执行开始时间
  cases.[N].exec_finish
    string    用例执行完成时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "author": "52b5a18ae29f4d548241a4a248b91ed1",
  "cases": [
    {
      "error": null,
      "exec_finish": null,
      "exec_start": null,
      "name": "新建用例",
      "result": null,
      "task_id": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
      "uri": 45793
    }
  ],
  "create_time": "2023-11-14T11:25:35.000+00:00",
  "error_info": null,
  "group_name": 0,
  "project_id": "545b13e441bd4b879dbd4778f18a5f34",
  "region": "roma-dev-2-x86",
  "request_data": {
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
  "script_type": "GO",
  "state": "NEW",
  "task_id": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
  "task_name": "新建一个名为1699961134的用例",
  "task_type": "CPTS",
  "test_suite_id": 43037,
  "update_time": "2023-11-14T11:25:35.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
