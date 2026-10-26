# ShowGitopsStatistics

统计某个用户所有配置集合的运行状态

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/configsets/statistics`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    分页获取列表时，页的大小，默认为-1
  --offset
    optional    integer    query    分页获取列表时，起始偏移量，默认为0
  --order
    optional    string    query    分页获取列表时，排序方向，支持desc和asc，默认desc：
    - desc：降序排序
    - asc：升序排序
  --order_by
    optional    string    query    分页获取列表时，排序参数，支持create_at和update_at，默认create_at：
    - create_at：按创建时间排序
    - update_at：按更新时间排序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS ShowGitopsStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ShowGitopsStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS ShowGitopsStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  overviewStatus.configSetTotalNum
    integer    配置集合总数
  overviewStatus.healthStatusNum
    integer    健康状态的配置集合数量
  overviewStatus.failedStatusNum
    integer    失败状态的配置集合数量
  overviewStatus.unknownStatusNum
    integer    未知状态的配置集合数量
  overviewStatus.progressingStatusNum
    integer    正在处理中的配置集合数量
  items.[N].clusterID
    string    集群id
  items.[N].configSetTotalNum
    integer    集群中配置集合的总数
  items.[N].healthStatusNum
    integer    健康状态的配置集合数量
  items.[N].failedStatusNum
    integer    失败状态的配置集合数量
  items.[N].unknownStatusNum
    integer    未知状态的配置集合数量
  items.[N].progressingStatusNum
    integer    正在处理中的配置集合数量
  items.[N].k8sResourceNum
    integer    与集群关联的Kubernetes资源数量
  items.[N].sourceRepoNum
    integer    与集群关联的源代码仓库数量
  total
    integer    所有页的结果的总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "clusterID": "375f1918-5924-11ee-bfe7-0255ac1001b8",
      "configSetTotalNum": 1,
      "failedStatusNum": 1,
      "sourceRepoNum": 1
    },
    {
      "clusterID": "620a2278-568c-11ee-a207-0255ac10004d"
    }
  ],
  "overviewStatus": {
    "configSetTotalNum": 1,
    "failedStatusNum": 1
  },
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
