# ListDdms

查询实例列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：
    
    分页参数: 每页记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于0且小于等于128。
    
    **默认取值**：
    
    默认值是10。
  --offset
    optional    integer    query    **参数解释**：
    
    分页参数: 起始值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于等于0。
    
    **默认取值**：
    
    默认值是0。
```

## 请求示例

```bash
hcloud DDM ListDdms --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_num
    integer    **参数解释**：
    
    实例数量。
    
    **参数范围**：
    
    不涉及。
  instances.[N].id
    string    **参数解释**：
    
    实例ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].status
    string    **参数解释**：
    
    实例状态。
    
    **参数范围**：
    
    不涉及。
  instances.[N].name
    string    **参数解释**：
    
    实例名称。
    
    **参数范围**：
    
    不涉及。
  instances.[N].updated
    string    **参数解释**：
    
    更新时间。
    
    **参数范围**：
    
    不涉及。
  instances.[N].description
    string    **参数解释**：
    
    描述。
    
    **参数范围**：
    
    不涉及。
  instances.[N].available_zone
    string    **参数解释**：
    
    可用区。
    
    **参数范围**：
    
    不涉及。
  instances.[N].vpc_id
    string    **参数解释**：
    
    虚拟私有云ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].subnet_id
    string    **参数解释**：
    
    子网ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].security_group_id
    string    **参数解释**：
    
    安全组ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].node_count
    integer    **参数解释**：
    
    节点数量。
    
    **参数范围**：
    
    不涉及。
  instances.[N].access_ip
    string    **参数解释**：
    
    访问IP。
    
    **参数范围**：
    
    不涉及。
  instances.[N].access_port
    string    **参数解释**：
    
    访问端口。
    
    **参数范围**：
    
    不涉及。
  instances.[N].core_count
    string    **参数解释**：
    
    核数。
    
    **参数范围**：
    
    不涉及。
  instances.[N].ram_capacity
    string    **参数解释**：
    
    内存大小。
    
    **参数范围**：
    
    不涉及。
  instances.[N].error_msg
    string    **参数解释**：
    
    错误信息。
    
    **参数范围**：
    
    不涉及。
  instances.[N].node_status
    string    **参数解释**：
    
    节点状态。
    
    **参数范围**：
    
    不涉及。
  instances.[N].maintenance_time
    string    **参数解释**：
    
    维护时间。
    
    **参数范围**：
    
    不涉及。
  instances.[N].enterprise_project_id
    string    **参数解释**：
    
    企业项目ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].project_id
    string    **参数解释**：
    
    项目ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].engine_version
    string    **参数解释**：
    
    引擎版本。
    
    **参数范围**：
    
    不涉及。
  instances.[N].order_id
    string    **参数解释**：
    
    订单ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].admin_user_name
    string    **参数解释**：
    
    管理员账号。
    
    **参数范围**：
    
    不涉及。
  instances.[N].enable_ssl
    boolean    **参数解释**：
    
    是否支持ssl。
    
    **参数范围**：
    
    不涉及。
  instances.[N].flavor_ref
    string    **参数解释**：
    
    规格码。
    
    **参数范围**：
    
    不涉及。
  instances.[N].tags.[N].key
    string    **参数解释**：
    
    标签名称。
    
    **参数范围**：
    
    不涉及。
  instances.[N].tags.[N].value
    string    **参数解释**：
    
    标签值。
    
    **参数范围**：
    
    不涉及。
  page_size
    integer    **参数解释**：
    
    分页大小。
    
    **参数范围**：
    
    不涉及。
  total
    integer    **参数解释**：
    
    实例总量。
    
    **参数范围**：
    
    不涉及。
  total_page
    integer    **参数解释**：
    
    总分页数。
    
    **参数范围**：
    
    不涉及。
  page_no
    integer    **参数解释**：
    
    分页序号。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "access_ip": "172.16.244.143",
      "access_port": "5066",
      "available_zone": "cn-southwest-244d",
      "core_count": 4,
      "created": "2026-01-15T03:19:38+0000",
      "enable_ssl": false,
      "engine_version": "3.1.3.0",
      "enterprise_project_id": 0,
      "flavor_ref": "ddm.c6.xlarge.2",
      "id": "c4bb9a03f1xxxxxxxxxx690ff3d07cb9in09",
      "name": "ddm-c3kuorong",
      "node_count": 2,
      "node_status": "RUNNING,RUNNING",
      "project_id": "a8e2a5e2a6xxxxxxxxxx5af5b9ddabe5",
      "ram_capacity": 8,
      "security_group_id": "7932c40f-1xxxxxxxxxx104-383e38b9cd49",
      "status": "RUNNING",
      "subnet_id": "064ffac9-5xxxxxxxxxx22f-35d4d7ec695d",
      "tags": [],
      "updated": "2026-01-17T13:21:54+0000",
      "vpc_id": "50dd8a41-6xxxxxxxxxx596-2fce22655cb0"
    },
    {
      "access_ip": "172.16.243.90",
      "access_port": "5066",
      "available_zone": "cn-southwest-244d",
      "core_count": 16,
      "created": "2026-01-14T06:19:45+0000",
      "enable_ssl": false,
      "engine_version": "3.1.8.1",
      "enterprise_project_id": 0,
      "flavor_ref": "ddm.c6.4xlarge.2",
      "id": "992bbb96eaxxxxxxxxxx9681401cadedin09",
      "name": "ddm-ac8test",
      "node_count": 1,
      "node_status": "RUNNING",
      "project_id": "a8e2a5e2a6xxxxxxxxxx5af5b9ddabe5",
      "ram_capacity": 32,
      "security_group_id": "7932c40f-1xxxxxxxxxx104-383e38b9cd49",
      "status": "RUNNING",
      "subnet_id": "064ffac9-5xxxxxxxxxx22f-35d4d7ec695d",
      "tags": [],
      "updated": "2026-01-17T13:21:54+0000",
      "vpc_id": "0dd8a41-6exxxxxxxxxx96-2fce22655cb0"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
