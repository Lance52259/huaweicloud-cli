# CreateEndpoint

创建访问端点。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    endpoint名称，租户下唯一，由字母、数字、点、下划线和中划线组成，必须以字母或数字开头
  --subnet_id
    required    string    body    访问端点所在的子网的ID
  --vpc_id
    required    string    body    访问端点所在的VPC的ID
  --description
    optional    string    body    描述
```

## 请求示例

1. 执行 `hcloud EG CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EG CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    访问端点ID
  name
    string    用户指定的访问端点名称
  vpc_id
    string    访问端点所在的VPC的ID
  subnet_id
    string    访问端点所在的子网的ID
  domain
    string    访问域名
  description
    string    描述
  status
    string    访问端点状态
  error_info.error_code
    string    错误码
  error_info.error_detail
    string    错误详情
  error_info.error_msg
    string    错误信息
  type
    string    访问端点类型
  scalable
    boolean    是否可更新
  created_time
    string    创建UTC时间
  updated_time
    string    更新UTC时间
  endpoints.[N].endpoint_service_id
    string    访问端点的服务ID
  endpoints.[N].endpoint_service_name
    string    访问端点的服务名称
  endpoints.[N].marker_id
    string    访问端点的终端节点的报文ID
  endpoints.[N].id
    string    访问端点的终端节点ID
  endpoints.[N].ip
    string    访问端点的终端节点IP
  endpoints.[N].created_time
    string    访问端点的终端节点创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
