# ShowResourceDetailAccessKey

获取所监控或者统计的AK详情列表。

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/resource/access-key`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_type
    optional    string    query    算法类型，默认空字符串，0：国密，1：国际
  --app_id
    optional    string    query    应用id，默认空字符串，默认查询所有的应用
  --certificate_type
    optional    string    query    证书类型，默认空字符串，0：根证书，1：业务证书
  --cluster_id
    optional    string    query    集群id，默认空字符串，默认查询所有集群
  --from
    optional    integer    query    查询起始时间戳，毫秒级时间戳，默认为0，默认从三天前查询
  --limit
    optional    integer    query    页面大小，不超过1500
  --offset
    optional    integer    query    页数，默认1
  --service_type
    optional    string    query    密码服务类型，默认空字符串，默认查询所有密码服务类型
  --to
    optional    string    query    查询终止时间戳，毫秒级时间戳，默认为0，默认查询到当前时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPCS ShowResourceDetailAccessKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowResourceDetailAccessKey --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "service_type": "value",
    "to": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPCS ShowResourceDetailAccessKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    资源名称
  ak_list.[N].success_rate
    number    成功率
  ak_list.[N].fail_rate
    number    失败率
  ak_list.[N].success_count
    integer    成功次数
  ak_list.[N].total_count
    integer    总次数
  ak_list.[N].average_value
    number    平均值
  ak_list.[N].total_value
    number    总数
  ak_list.[N].app_id
    string    应用ID
  ak_list.[N].app_name
    string    应用名称
  ak_list.[N].access_key_id
    string    访问密钥ID
  ak_list.[N].access_key_name
    string    访问密钥名称
  ak_list.[N].status
    integer    访问密钥状态
  ak_list.[N].last_access_time
    integer    最后访问时间，UNIX时间戳，单位毫秒
  total_count
    integer    访问密钥总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ak_list": [
    {
      "access_key_id": "23111b6957114ba3b810b30aae11d1e3",
      "access_key_name": "*",
      "app_id": "609e2dca2a184dfda1e733f3749963f5",
      "app_name": "12",
      "average_value": 0,
      "fail_rate": 0,
      "last_access_time": null,
      "status": 1,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 0,
      "total_value": 0
    },
    {
      "access_key_id": "3573232470ef4230b6c3afbe97d45fae",
      "access_key_name": "123",
      "app_id": "609e2dca2a184dfda1e733f3749963f5",
      "app_name": "12",
      "average_value": 0,
      "fail_rate": 0,
      "last_access_time": null,
      "status": 1,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 0,
      "total_value": 0
    }
  ],
  "metric_name": "访问密钥的详情信息",
  "total_count": 6
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
