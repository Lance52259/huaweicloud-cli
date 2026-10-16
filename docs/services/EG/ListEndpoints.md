# ListEndpoints

查询访问端点。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fuzzy_name
    optional    string    query    指定查询访问端点的名称,模糊查询
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --name
    optional    string    query    指定查询访问端点的名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --sort
    optional    string    query    指定查询排序
  --subnet_id
    optional    string    query    指定查询访问端点的SubnetId
  --type
    optional    string    query    指定查询访问端点的类型
  --vpc_id
    optional    string    query    指定查询访问端点的vpcId
```

## 请求示例

1. 执行 `hcloud EG ListEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListEndpoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value",
    "subnet_id": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud EG ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].id
    string    访问端点ID
  items.[N].name
    string    用户指定的访问端点名称
  items.[N].vpc_id
    string    访问端点所在的VPC的ID
  items.[N].subnet_id
    string    访问端点所在的子网的ID
  items.[N].domain
    string    访问域名
  items.[N].description
    string    描述
  items.[N].status
    string    访问端点状态
  items.[N].error_info.error_code
    string    错误码
  items.[N].error_info.error_detail
    string    错误详情
  items.[N].error_info.error_msg
    string    错误信息
  items.[N].type
    string    访问端点类型
  items.[N].scalable
    boolean    是否可更新
  items.[N].created_time
    string    创建UTC时间
  items.[N].updated_time
    string    更新UTC时间
  items.[N].endpoints.[N].endpoint_service_id
    string    访问端点的服务ID
  items.[N].endpoints.[N].endpoint_service_name
    string    访问端点的服务名称
  items.[N].endpoints.[N].marker_id
    string    访问端点的终端节点的报文ID
  items.[N].endpoints.[N].id
    string    访问端点的终端节点ID
  items.[N].endpoints.[N].ip
    string    访问端点的终端节点IP
  items.[N].endpoints.[N].created_time
    string    访问端点的终端节点创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
