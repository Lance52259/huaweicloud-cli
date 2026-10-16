# UpgradeDetail

由于升级过程时间较长，该接口可以展示当前升级（切换AZ）节点的各个阶段信息。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/upgrade/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    待升级的集群的ID。
  --action_mode
    optional    string    query    查询升级行为。
    - 查询集群版本升级详情：不填写该参数。
    - 查询切换AZ详情：当前仅支持AZ_MIGRATION。
  --limit
    optional    integer    query    查询返回终端节点服务的连接列表限制每页个数，即每页返回的个数。
  --offset
    optional    integer    query    偏移量。 偏移量为一个大于0小于终端节点服务总个数的整数， 表示从偏移量后面的终端节点服务开始查询。
```

## 请求示例

1. 执行 `hcloud CSS UpgradeDetail/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpgradeDetail/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_mode": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CSS UpgradeDetail/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  totalSize
    integer    下发执行接口次数。
  detailList.[N].id
    string    任务ID。
  detailList.[N].startTime
    string    升级开始时间。
  detailList.[N].endTime
    string    升级结束时间。
  detailList.[N].status
    string    任务状态。
    - RUNNING：升级中。
    - SUCCESS：升级成功。
    - FAILED：升级失败。
    - PARTIAL_FAILED：部分升级失败。
  detailList.[N].agencyName
    string    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  detailList.[N].imageInfo.id
    string    可以升级的目标镜像ID。
  detailList.[N].imageInfo.displayName
    string    可以升级的目标镜像名称。
  detailList.[N].imageInfo.imageDesc
    string    镜像描述信息。
  detailList.[N].imageInfo.datastoreType
    string    镜像引擎类型。
  detailList.[N].imageInfo.datastoreVersion
    string    镜像引擎版本。
  detailList.[N].imageInfo.priority
    integer    优先级。
  detailList.[N].totalNodes
    string    所有需要升级的节点名称集合。
  detailList.[N].completedNodes
    string    所有升级完成的节点名称集合。
  detailList.[N].currentNodeName
    string    当前正在升级的节点名称。
  detailList.[N].executeTimes
    string    重试次数。
  detailList.[N].migrateParam
    string    集群当前升级的行为。当有query参数时显示该返回值。
  detailList.[N].finalAzInfoMap
    string    集群升级预期结果。当有query参数时显示该返回值。
  detailList.[N].currentNodeDetail.[N].order
    integer    升级任务序号。
  detailList.[N].currentNodeDetail.[N].name
    string    升级任务名称。
  detailList.[N].currentNodeDetail.[N].status
    string    当前任务状态。
  detailList.[N].currentNodeDetail.[N].desc
    string    当前任务描述。
  detailList.[N].currentNodeDetail.[N].beginTime
    string    当前任务开始时间。
  detailList.[N].currentNodeDetail.[N].endTime
    string    当前任务结束时间。
  detailList.[N].batchSize
    integer    同时有多少个节点在迁移数据。
  detailList.[N].currentBatchNodes
    string    当前正在迁移数据的节点。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
