# ListUserServices

我的算法服务列表

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/algorithm/services/user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alg_status
    optional    array<string>    query    服务状态，支持多选。可选“service_running”、“service_deploying”、“service_failed”、“service_stopping”、“service_stopped”、“service_upgrading”、“service_finished”、“service_concerning”、“not_deployed”
  --is_paged
    optional    boolean    query    是否分页
  --name_like
    optional    string    query    服务名称，支持模糊匹配
  --order_by
    optional    string    query    排序方式，可选“asc”或“desc”，代表递增排序及递减排序
  --page_num
    optional    integer    query    第几页
  --page_size
    optional    integer    query    每页的最大条目数
  --sort_name
    optional    string    query    排序字段，可选“created_at”或“function_version”
```

## 请求示例

1. 执行 `hcloud VIAS ListUserServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS ListUserServices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alg_status": [
      "value1"
    ],
    "is_paged": true,
    "name_like": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "sort_name": "value"
  }
}
```

```bash
hcloud VIAS ListUserServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  service_list.[N].alg_id
    string    算法ID
  service_list.[N].service_id
    string    服务ID
  service_list.[N].service_name
    string    服务名称
  service_list.[N].package_id
    string    算法服务包ID
  service_list.[N].package_name
    string    算法服务包名称
  service_list.[N].company
    string    厂商名称
  service_list.[N].alg_version
    string    算法版本
  service_list.[N].function_version
    string    功能版本
  service_list.[N].tags.[N]
    array<string>    应用场景标签
  service_list.[N].created_at
    integer    创建时间
  service_list.[N].alg_status
    string    算法状态，取值为“service_running”、“service_deploying”、“service_failed”、“service_stopping”、“service_stopped”、“service_upgrading”、“service_finished”、“service_concerning”或者“not_deployed”
  service_list.[N].deploy_type
    string    部署类型，取值为“cloud”或者“edge”
  service_list.[N].alg_class
    string    算法类别，取值为“self”或者“partner”
  service_list.[N].request_mode
    string    请求模式，取值为“sync”或者“async”
  service_list.[N].description
    string    算法描述，信息非空时返回
  service_list.[N].error_msg
    string    服务异常信息，信息非空时返回
  service_list.[N].can_update
    boolean    是否可升级，值为true时返回
  service_list.[N].new_alg_id
    string    升级后的算法ID，可升级时返回
  total
    integer    总数数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "service_list": [
    {
      "alg_class": "self",
      "alg_id": "068ed4d8-077e-4ec9-aa19-bc******e925",
      "alg_status": "service_running",
      "can_update": true,
      "created_at": 1680008856502,
      "deploy_type": "edge",
      "function_version": "1.0",
      "new_alg_id": "3320b2b9-562b-4bee-bfee-0e******01c1",
      "request_mode": "async",
      "service_id": "331bcb4a-5b3c-4e67-87cc-6c******d77b",
      "service_name": "边缘入侵检测"
    },
    {
      "alg_class": "self",
      "alg_id": "5c73bd3f-6498-40e5-a40f-7b******1139",
      "alg_status": "service_stopped",
      "created_at": 1680005185627,
      "deploy_type": "cloud",
      "function_version": "1.0",
      "request_mode": "async",
      "service_id": "04dc08b7-da07-46ee-83e7-c3******f668",
      "service_name": "test-event-01"
    },
    {
      "alg_class": "self",
      "alg_id": "c01ec07f-874f-42f1-ba1d-15******d71b",
      "alg_status": "service_failed",
      "created_at": 1680008219078,
      "deploy_type": "cloud",
      "description": "测试云上算法",
      "function_version": "1.0",
      "request_mode": "async",
      "service_id": "db1ec2d2-d023-4d20-ab6f-bc******4eeb",
      "service_name": "TEST-CLOUD-ALG"
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
