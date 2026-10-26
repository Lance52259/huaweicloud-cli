# ListDeployTaskHistoryByDate

根据开始时间和结束时间查询项目下指定应用的历史部署记录列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/task/{{id}}/history`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
