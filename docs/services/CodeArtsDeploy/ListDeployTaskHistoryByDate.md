# ListDeployTaskHistoryByDate

根据开始时间和结束时间查询项目下指定应用的历史部署记录列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/task/{{id}}/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    任务id
  --end_date
    required    string    query    区间结束时间，格式yyyy-MM-dd。 开始时间和结束时间间隔不能超过30天
  --page
    required    integer    query    分页页码， 表示从此页开始查询， page大于等于1
  --size
    required    integer    query    每页显示的条目数量，size小于等于100
  --start_date
    required    string    query    区间开始时间，格式yyyy-MM-dd。 开始时间和结束时间间隔不能超过30天
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "page": 1,
    "size": 1,
    "start_date": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].duration
    string    部署用时
  result.[N].state
    string    应用状态
  result.[N].operator
    string    操作人用户名
  result.[N].execution_id
    string    部署记录id
  result.[N].start_time
    string    部署应用的开始时间
  result.[N].nickname
    string    操作人昵称
  result.[N].end_time
    string    部署应用的结束时间
  result.[N].release_id
    integer    部署记录序列号
  result.[N].type
    string    类型
  total_num
    integer    开始时间和结束时间内应用历史部署记录总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "duration": "00:16:53",
      "end_time": "2022-04-15 15:20:17",
      "execution_id": "50f18ce454a64ea5a62a33d56617b831",
      "nickname": "AB边账号",
      "operator": "devcloud_devcloud_l00490255_01",
      "release_id": 20,
      "start_time": "2022-04-15 15:03:24",
      "state": "succeeded",
      "type": "install"
    },
    {
      "duration": "00:15:31",
      "end_time": "2022-04-15 15:18:46",
      "execution_id": "f757fbe93d35494ba0ff73b34e2f79aa",
      "nickname": "AB边账号",
      "operator": "devcloud_devcloud_l00490255_01",
      "release_id": 19,
      "start_time": "2022-04-15 15:03:15",
      "state": "failed",
      "type": "install"
    }
  ],
  "total_num": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
