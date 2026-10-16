# BatchUpdateTaskStatus

批量启停任务

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/test-suites/{{test_suit_id}}/tasks/batch-update-task-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suit_id
    required    integer    path    工程id
  --cluster_id
    required    integer    body    资源组id
  --cluster_type
    required    string    body    资源组类型（共享资源组：shared-cluster-internet；私有资源组：private-cluster）
  --project_id
    required    integer    body    所属工程id
  --status
    required    integer    body    状态（9：启动任务；2：停止任务）
  --task_id_list.[N]
    required    array<integer>    body    任务id列表
  --enterprise_project_id
    optional    string    body    企业项目id
  --network_info.network_type
    optional    string    body    网络类型（固定值：internet）
  --type
    optional    integer    body    类型（0-旧版本任务；1-新版本任务）
  --without_package
    optional    integer    body    套餐包VUM不足的情况下用户选择是不是要走按需计费模式（当前版本固定值：0）
```

## 请求示例

1. 执行 `hcloud CPTS BatchUpdateTaskStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS BatchUpdateTaskStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": 1,
    "cluster_type": "value",
    "enterprise_project_id": "value",
    "network_info": {
      "network_type": "value"
    },
    "project_id": 1,
    "status": 1,
    "task_id_list": [
      {}
    ],
    "type": 1,
    "without_package": 1
  },
  "path": {
    "project_id": "value",
    "test_suit_id": 1
  }
}
```

```bash
hcloud CPTS BatchUpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  extend
    object    扩展字段
  result.[N].task_id
    integer    任务id
  result.[N].task_run_id
    integer    报告id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
