# ListGroup

获取实例组信息列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是10。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListGroup --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  group_list.[N].id
    string    组ID。
  group_list.[N].name
    string    组名称。
  group_list.[N].role
    string    组角色类型。
  group_list.[N].endpoint
    string    组连接地址，如未开启负载均衡，则返回的是组内节点连接地址串。
  group_list.[N].ipv6_endpoint
    string    组ipv6连接地址。
  group_list.[N].is_load_balance
    boolean    是否开启负载均衡。
  group_list.[N].is_default_group
    boolean    是否默认组。
  group_list.[N].cpu_num_per_node
    integer    单节点CPU核数。
  group_list.[N].mem_num_per_node
    integer    单节点内存大小,单位G。
  group_list.[N].architecture
    string    CPU架构。
  group_list.[N].node_list.[N].id
    string    节点ID。
  group_list.[N].node_list.[N].name
    string    节点名称。
  group_list.[N].node_list.[N].az
    string    节点所在AZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_list": [
    {
      "architecture": "X86",
      "cpu_num_per_node": 4,
      "endpoint": "x.x.x.x:5066",
      "id": "xxxxxxxxxxxxxxxxxxxxxgr09",
      "ipv6_endpoint": null,
      "is_default_group": false,
      "is_load_balance": true,
      "mem_num_per_node": 8,
      "name": "group-default",
      "node_list": [
        {
          "az": "some_az",
          "id": "yyyyyyyyyyyyyyyyyyyyyyyyyyyyyno09",
          "name": "node_01"
        }
      ],
      "role": "rw"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
