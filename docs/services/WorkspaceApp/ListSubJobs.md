# ListSubJobs

该接口用于查询异步子任务执行情况,sub_job_ids非空时offset和limit不会生效。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-server-sub-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_type
    required    string    query    job类型
    * `CREATE_SERVER` - 创建服务器
    * `DELETE_SERVER` - 删除服务器
    * `REJOIN_DOMAIN` - 服务器重新加域
    * `CHANGE_SERVER_IMAGE` - 修改服务器镜像
    * `REINSTALL_OS` - 服务器重装操作系统
    * `MIGRATE_SERVER` - 迁移服务器
    * `UPDATE_SERVER_TSVI` - 更新虚拟IP配置
    * `UPGRADE_ACCESS_AGENT` - hda升级
    * `SCHEDULED_TASK` - 定时任务
    * `UPDATE_FREEZE_STATUS` - 更新服务器冻结状态
  --job_id
    optional    string    query    任务ID。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --status
    optional    string    query    job详情的状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 成功
    * `FAILED` - 失败
    * `ABNORMAL` - 异常
    * `ROLLBACK` - 回滚中
    * `ABORTING` - 取消
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListSubJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListSubJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    子任务ID。
  items.[N].job_type
    string    job类型：
    * `CREATE_SERVER` - 创建服务器
    * `DELETE_SERVER` - 删除服务器
    * `UPDATE_FREEZE_STATUS` - 修改服务器冻结状态
    * `CREATE_SERVER_IMAGE` - 构建镜像
    * `REINSTALL_OS` - 重装操作系统
    * `CHANGE_SERVER_IMAGE` - 更换镜像
    * `REJOIN_DOMAIN` - 重新加域
    * `MIGRATE_SERVER` - 迁移服务器
    * `UPGRADE_ACCESS_AGENT` - hda升级
    * `UPDATE_SERVER_TSVI` - 更新虚拟会话IP
    * `SCHEDULED_TASK` - 定时任务job
    * `COLLECT_HDA_LOG` - 收集hda日志
    * `COLLECT_APS_LOG` - 收集aps日志
    * `CREATE_SERVER_SNAPSHOT` - 创建服务器快照
    * `DELETE_SERVER_SNAPSHOT` - 删除服务器快照
    * `RESTORE_SERVER_SNAPSHOT` - 恢复服务器快照
    * `BATCH_INSTALL_APP` - 批量安装应用
    * `INSTALL_CES_AGENT` - 安装CES服务AGENT
    * `UNINSTALL_CES_AGENT` - 卸载CES服务AGENT
  items.[N].job_resource_info.resource_id
    string    资源ID。
  items.[N].job_resource_info.resource_name
    string    产物名称，或者被操作资源名称。
  items.[N].begin_time
    string    任务创建时间。
  items.[N].end_time
    string    任务结束时间。
  items.[N].status
    string    job详情的状态
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 成功
    * `FAILED` - 失败
    * `ABNORMAL` - 异常
    * `ROLLBACK` - 回滚中
    * `ABORTING` - 终止中
  items.[N].error_code
    string    任务执行失败时的错误码。
  items.[N].error_message
    string    任务失败原因。
  items.[N].project_id
    string    项目ID。
  items.[N].job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "id": "1",
      "job_id": "1",
      "job_resource_info": {
        "resource_id": "a1a1245-xxxx123d-1425af14",
        "resource_name": "APS-20220902093902-AYOASWQDEJ"
      },
      "job_type": "CREATE_SERVER",
      "project_id": "325f2346-xxxx123d-1425af14",
      "status": "WAITING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
