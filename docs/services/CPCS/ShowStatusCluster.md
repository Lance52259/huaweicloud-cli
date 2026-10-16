# ShowStatusCluster

CPCS服务创建的集群的状态监控

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/cluster/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    应用ID，默认空字符串，默认查询所有应用。
  --cluster_id
    optional    string    query    集群ID，默认空字符串，默认查询所有集群。
  --filter
    optional    string    query    统计类型，默认min，默认用统计周期中数据的最小值。
  --from
    optional    integer    query    查询范围起始时间，毫秒时间戳，默认为0，默认查询三天前。
  --instance_id
    optional    string    query    集群ID，默认空字符串，默认查询所有集群。
  --period
    optional    integer    query    数据统计周期，默认0，默认为5分钟。
  --server_type
    optional    string    query    服务类型，默认空字符串，默认查询所有服务类型。
  --to
    optional    integer    query    查询范围终止时间，毫秒时间戳，默认为0，默认查询到当前时间。
```

## 请求示例

1. 执行 `hcloud CPCS ShowStatusCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowStatusCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "instance_id": "value",
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowStatusCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    资源名称
  cluster_list.[N]
    array<string>    集群列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_list": [
    {
      "average_value": 0,
      "cluster_id": "1f5dc381828240f088c20f197973416e",
      "cluster_name": "test_xx",
      "fail_rate": 1,
      "limit": false,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 1,
      "total_value": 0
    },
    {
      "average_value": 0,
      "cluster_id": "227c92f3b5e849e3bbff50f1b57c2143",
      "cluster_name": "fdsfs",
      "fail_rate": 0,
      "limit": false,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 0,
      "total_value": 0
    }
  ],
  "metric_name": "集群健康状态"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
