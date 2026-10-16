# ListItaSubJobs

该接口用于查询异步任务执行情况，比如查询创建桌面的执行状态。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspace-sub-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_pool_id
    optional    string    query    桌面池ID。
  --job_id
    optional    string    query    任务ID。 “job_type”与“job_id”建议至少填写一个。
  --job_type
    optional    string    query    任务类型。 “job_type”与“job_id”建议至少填写一个
     - createDesktops：创建桌面任务。
     - applyWorkspace：开通云桌面服务。
     - cancelWorkspace：注销云桌面服务。
     - expandVolumes: 扩容磁盘。
     - addVolumes: 添加磁盘。
     - rebuildDesktops：重建桌面系统盘。
     - createSnapshot：创建磁盘快照。
     - deleteSnapshot：删除磁盘快照。
     - deleteDesktops：删除桌面。
     - desktopRejoinDomain：桌面重新加域。
     - operateDesktops：操作桌面。
     - restoreDesktopBySnapshot：使用快照恢复桌面。
     - desktopToImage：桌面转镜像。
     - attachDesktops：分配桌面。
     - deleteVolumes：删除桌面磁盘（数据盘）。
     - createWksSnapshot：创建快照。
     - deleteWksSnapshot：删除快照。  
     - createDesktopPool：创建桌面池。
     - expandDesktopPool：扩容桌面池。 
     - deleteDesktopPoolVolumes：桌面池删除桌面磁盘（数据盘）。
     - rebuildDesktopPool：桌面池重建系统盘。
     - addDesktopPoolVolumes：桌面池添加磁盘。
     - detachDesktops：解绑桌面池桌面。
     - attachDesktopPool：分配桌面池桌面。
     - batchDetachDesktops：批量解绑桌面用户。
     - executeDesktopsAction：桌面操作。
     - changeDesktopNetwork：桌面切换网络。
     - batchChangeDesktopNetwork：桌面切换网络。
  --limit
    optional    integer    query    用于分页查询，取值范围0~1000，默认1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --status
    optional    string    query    任务状态
    - SUCCESS：成功。
    - RUNNING：运行中。
    - FAILED：失败。
    - WAITING：等待。
```

## 请求示例

1. 执行 `hcloud Workspace ListItaSubJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListItaSubJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_pool_id": "value",
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud Workspace ListItaSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    任务列表总数。
  jobs.[N].id
    string    子任务ID。
  jobs.[N].job_type
    string    任务类型。
  jobs.[N].entities.desktop_id
    string    桌面ID。
  jobs.[N].entities.product_id
    string    套餐ID。
  jobs.[N].entities.user_name
    string    用户名。
  jobs.[N].entities.desktop_name
    string    桌面名称。
  jobs.[N].entities.ip_address
    string    ip地址。
  jobs.[N].begin_time
    string    任务创建时间。
  jobs.[N].end_time
    string    任务结束时间。
  jobs.[N].status
    string    任务状态。
  jobs.[N].error_code
    string    任务执行失败时的错误码。
  jobs.[N].fail_reason
    string    任务失败原因。
  jobs.[N].host
    string    任务执行的服务器IP。
  jobs.[N].project_id
    string    项目ID。
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].process
    integer    任务进度。
  jobs.[N].attach_user
    string    关联用户。
  jobs.[N].entity
    string    操作对象。
  jobs.[N].ip_address
    string    ip地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "begin_time": "2020-04-10 06:45:14",
      "end_time": "2020-04-10 07:06:10",
      "entities": {
        "desktop_id": "9d30c8ac-77b5-4453-80da-8f027223ee99",
        "product_id": "workspace.c2.large.windows",
        "user_name": "user-test-01"
      },
      "id": "e43caef5-e478-4624-9e8c-b0b636331cbc",
      "job_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d",
      "job_type": "createDesktops",
      "status": "RUNNING"
    },
    {
      "begin_time": "2020-04-10 06:45:14",
      "end_time": "2020-04-10 07:05:49",
      "entities": {
        "desktop_id": "14cccba0-12a6-4b66-9fd9-57290328f8da",
        "product_id": "workspace.c2.large.windows",
        "user_name": "user-test-01"
      },
      "id": "cf5043e9-dd94-43be-9c07-6dba5d43c4d2",
      "job_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d",
      "job_type": "createDesktops",
      "status": "RUNNING"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
