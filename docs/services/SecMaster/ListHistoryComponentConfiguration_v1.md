# ListHistoryComponentConfiguration

获取组件历史版本的配置数据

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    组件ID
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --sort_dir
    optional    string    query    排序顺序
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud SecMaster ListHistoryComponentConfiguration/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListHistoryComponentConfiguration/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListHistoryComponentConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    列表总数
  records.[N].configuration_status
    string    节点配置状态 UN_SAVED 未保存 SAVE_AND_UN_DEPLOY 保存未部署 DEPLOYING正在部署
    MOVE_AND_UN_DEPLOY 移除未应用 FAIL_DEPLOY部署失败 DEPLOYED已部署
  records.[N].list.[N].configuration_id
    string    id
  records.[N].list.[N].file_name
    string    文件名
  records.[N].list.[N].file_type
    string    文件类型
  records.[N].list.[N].node_id
    string    节点id
  records.[N].list.[N].param
    string    参数
  records.[N].list.[N].type
    string    类型
  records.[N].list.[N].version
    string    版本
  records.[N].node_id
    string    节点ID
  records.[N].node_name
    string    节点名
  records.[N].node_status
    string    枚举 节点状态 NORMAL正常 ANOMALIES异常 FAULTS 故障 LOST_CONTACT 失联
  records.[N].specification
    string    节点规格
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
