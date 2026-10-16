# ShowInstance

查询指定DDM实例的详细信息。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
```

## 请求示例

```bash
hcloud DDM ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    DDM实例ID。
  status
    string    DDM实例状态。
  name
    string    DDM实例名称。
  created
    string    DDM实例创建时间。
  updated
    string    DDM实例最后更新时间。
  available_zone
    string    DDM实例可用区名称。
  vpc_id
    string    虚拟私有云的ID。
  subnet_id
    string    子网ID。
  security_group_id
    string    安全组ID。
  node_count
    integer    节点数量。
  access_ip
    string    DDM实例访问地址。
  access_port
    string    DDM实例访问端口。
  node_status
    string    节点状态。
  core_count
    string    cpu个数。
  ram_capacity
    string    内存大小，单位为G。
  error_msg
    string    响应信息，若无异常信息则不返回该参数。
  project_id
    string    项目ID。
  order_id
    string    订单ID。包周期实例的订单ID，按需实例为空。
  enterprise_project_id
    string    企业项目ID。
  engine_version
    string    引擎版本号（Core实例版本号）。
  nodes.[N].status
    string    DDM实例节点状态。
  nodes.[N].port
    string    DDM实例节点port。
  nodes.[N].ip
    string    DDM实例节点IP。
  nodes.[N].group_id
    string    节点所在组ID。
  nodes.[N].node_id
    string    节点ID。
  admin_user_name
    string    管理员账号用户名。
    - 长度为1-32个字符。
    - 必须以字母开头。
    - 可以包含字母，数字、下划线，不能包含其它特殊字符。
  enable_ssl
    boolean    是否开启SSL。
  flavor_ref
    string    规格码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_ip": "192.168.0.160",
  "access_port": "5066",
  "admin_user_name": "root",
  "available_zone": "az1xahz",
  "core_count": "2",
  "created": "2021-11-09T03:30:01+0000",
  "enable_ssl": false,
  "engine_version": "3.0.6",
  "enterprise_project_id": "0",
  "flavor_ref": "dm.c6.large.x",
  "id": "1f5c9fd6cd984056ba89c8c87cc03278in09",
  "name": "BUG-ddm2-test",
  "node_count": 1,
  "node_status": "RUNNING",
  "nodes": [
    {
      "ip": "192.168.0.160",
      "port": 5066,
      "status": "RUNNING"
    }
  ],
  "project_id": "070c071d8e80d58c2f42c0121b10cf9f",
  "ram_capacity": "8",
  "security_group_id": "bc28ef93-0083-4652-bce6-381e14284db6",
  "status": "RUNNING",
  "subnet_id": "48f270ef-af70-4ad9-bb1c-c28dd5b37f93",
  "updated": "2021-12-15T09:12:58+0000",
  "vpc_id": "cfaa4024-0603-4aba-81d4-2203b4ad26fb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
