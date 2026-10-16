# ShowTaskSet

查询任务集

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/all-tasks/{{test_suite_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移
```

## 请求示例

```bash
hcloud CPTS ShowTaskSet --cli-profile=profileName --project_id=value --test_suite_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  extend.[N]
    array<string>    扩展信息
  message
    string    响应消息
  tasks.[N].bench_concurrent
    integer    基准并发
  tasks.[N].description
    string    描述信息
  tasks.[N].id
    integer    任务Id
  tasks.[N].name
    string    任务名称
  tasks.[N].operate_mode
    integer    任务压测模式
  tasks.[N].task_run_info.id
    integer    任务id
  tasks.[N].task_run_info.run_type
    integer    任务类型（0：旧版本任务；1：新版本任务）
  tasks.[N].update_time
    string    更新时间
  tasks.[N].parallel
    boolean    任务间用例是否并行执行
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": [],
  "message": "success",
  "tasks": [
    {
      "bench_concurrent": 100,
      "description": "",
      "id": 52631,
      "name": "task1",
      "operate_mode": 2,
      "parallel": true,
      "task_run_info": {
        "id": 0,
        "run_type": 0
      },
      "update_time": "2022-01-05T11:16:08.415954+08:00"
    },
    {
      "bench_concurrent": 100,
      "description": "",
      "id": 52621,
      "name": "task2",
      "operate_mode": 2,
      "parallel": true,
      "task_run_info": {
        "id": 0,
        "run_type": 0
      },
      "update_time": "2021-12-31T15:43:53.014385+08:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
