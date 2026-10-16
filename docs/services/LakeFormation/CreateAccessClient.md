# CreateAccessClient

创建服务接入客户端。
其他限制：
  同一个实例下默认最多创建20个接入客户端。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/access-clients`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --name
    required    string    body    客户端名称
  --access_connections.[N].domain
    optional    string    body    接入域名，通过IP接入访问Lakeformation API时，需在请求头中添加HOST参数并传入该域名。
  --access_connections.[N].vpcep_id
    optional    string    body    虚拟私有云终端节点ID。在 接入管理-创建客户端-前往VPC创建-VPC终端节点 创建和查看。
  --access_connections.[N].vpcep_service_name
    optional    string    body    终端节点服务名称。最大长度为64个字符。
  --access_mode
    optional    string    body    接入模式，
    SYSTEM：系统默认模式，由系统自动创建vpcep连接，也是推荐方式。该模式下vpc_id、subnet_id必填。
    CUSTOM：定制模式，由外部服务自行创建vpcep连接，适用于跨租户场景等。该模式下access_connection必填。
  --subnet_id
    optional    string    body    子网ID
  --vpc_id
    optional    string    body    VPC ID
```

## 请求示例

1. 执行 `hcloud LakeFormation CreateAccessClient --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateAccessClient --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_connections": [
      {
        "domain": "value",
        "vpcep_id": "value",
        "vpcep_service_name": "value"
      }
    ],
    "access_mode": "value",
    "name": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LakeFormation CreateAccessClient --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    客户端ID
  name
    string    客户端名称
  access_mode
    string    接入模式,SYSTEM,CUSTOM,AUTO
  status
    string    客户端状态,CREATING,RUNNING,DELETING,DELETED,CREATE_FAIL,DELETE_FAIL
  vpc_id
    string    VPC ID
  subnet_id
    string    子网ID
  access_connections.[N].vpcep_id
    string    虚拟私有云终端节点ID。在 接入管理-创建客户端-前往VPC创建-VPC终端节点 创建和查看。
  access_connections.[N].ip
    string    接入IP
  access_connections.[N].owner
    string    拥有者
  access_connections.[N].domain
    string    接入域名，通过IP接入访问Lakeformation API时，需在请求头中添加HOST参数并传入该域名。
  create_time
    string    实例创建时间戳
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "access_mode": "SYSTEM",
  "id": "gs23xxxxxxxxxxxxxxxxxxxxxxxxxxxxfgs2",
  "name": "lakeformation_client",
  "status": "CREATING",
  "subnet_id": "d3fcxxxxxxxxxxxxxxxxxxxxxxxxxxxx8f1e",
  "vpc_id": "d3fcxxxxxxxxxxxxxxxxxxxxxxxxxxxx8f1e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
