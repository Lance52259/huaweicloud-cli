# ListMembers

查询属于某个后端云服务器组的后端云服务器。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/pools/{{pool_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    后端云服务器组id
  --address
    optional    string    query    后端云服务器对应的IP地址。
  --admin_state_up
    optional    boolean    query    后端云服务器的管理状态。取值范围：true/false。
  --enterprise_project_id
    optional    string    query    企业项目ID。
    不传时查询default企业项目（即enterprise_project_id=0）下的资源，鉴权按照default企业项目鉴权。
    如果传值enterprise_project_id=all_granted_eps，则表示查询所有有权限的企业项目下的资源。
    其他情况则传已存在的企业项目ID。此时会校验ID，若不存在或格式错误则报错。
  --id
    optional    string    query    后端云服务器的ID。
  --limit
    optional    integer    query    分页查询中每页的后端服务器个数
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的后端服务器的id。不指定时表示查询第一页。
  --name
    optional    string    query    后端云服务器的名称。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --protocol_port
    optional    integer    query    后端云服务器后端端口的协议号。
  --subnet_id
    optional    string    query    后端云服务器所在的子网ID。
  --weight
    optional    integer    query    后端云服务器的权重。
```

## 请求示例

1. 执行 `hcloud ELB ListMembers/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListMembers/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "pool_id": "value",
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "admin_state_up": true,
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "protocol_port": 1,
    "subnet_id": "value",
    "weight": 1
  }
}
```

```bash
hcloud ELB ListMembers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].id
    string    后端云服务器ID
  members.[N].project_id
    string    后端云服务器所在的项目ID。
  members.[N].tenant_id
    string    后端云服务器所在的项目ID。
  members.[N].name
    string    后端云服务器名称。
  members.[N].admin_state_up
    boolean    后端云服务器的管理状态；该字段虽然支持创建、更新，但实际取值决定于后端云服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
  members.[N].protocol_port
    integer    后端端口和协议号
  members.[N].subnet_id
    string    后端云服务器所在的子网ID。该子网和后端云服务器关联的负载均衡器的子网必须在同一VPC下。只支持指定IPv4的子网ID。暂不支持IPv6。
  members.[N].address
    string    后端云服务器的对应的IP地址，这个IP必须在subnet_id字段的子网网段中。例如：192.168.3.11。只能指定为主网卡的IP。
  members.[N].weight
    integer    后端云服务器的权重，请求按权重在同一后端云服务器组下的后端云服务器间分发。权重为0的后端不再接受新的请求。当后端云服务器所在的后端云服务器组的lb_algorithm的取值为SOURCE_IP时，该字段无效。
  members.[N].operating_status
    string    后端云服务器的健康状态，取值：
    
    ONLINE：健康检查在线，后端服务正常。
    OFFLINE：健康检查离线，后端服务异常，负载均衡器不再向异常的后端发送流量。
    NO_MONITOR：无检查检查。未创建检查检查或健康检查的admin_state_up字段为false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "address": "10.0.0.8",
      "admin_state_up": true,
      "id": "9a7aff27-fd41-4ec1-ba4c-3eb92c629313",
      "name": "member-name",
      "operating_status": "ONLINE",
      "project_id": "1a3e005cf9ce40308c900bcb08e5320c",
      "protocol_port": 80,
      "subnet_id": "013d3059-87a4-45a5-91e9-d721068ae0b2",
      "tenant_id": "1a3e005cf9ce40308c900bcb08e5320c",
      "weight": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
