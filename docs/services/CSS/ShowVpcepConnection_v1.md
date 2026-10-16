# ShowVpcepConnection

该接口用于获取终端节点连接。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/vpcepservice/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待查询的集群ID。
  --limit
    optional    integer    query    指定查询个数，默认值为10，即一次查询10个任务信息。
  --offset
    optional    integer    query    指定查询起始值，默认值为1，即从第1个任务开始查询。
```

## 请求示例

```bash
hcloud CSS ShowVpcepConnection/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections.[N].id
    string    终端节点ID。
  connections.[N].status
    string    终端节点状态。
    - accepted：允许该终端节点连接。
    - rejected：拒绝该终端节点连接。
  connections.[N].maxSession
    string    最大连接数。
  connections.[N].specificationName
    string    终端节点名称。
  connections.[N].created_at
    string    创建时间，格式为ISO8601：CCYY-MM-DDThh:mm:ss。
  connections.[N].update_at
    string    更新时间。默认为null。
  connections.[N].domain_id
    string    拥有者。
  connections.[N].vpcepIp
    string    终端节点IPv4。
  connections.[N].vpcepIpv6Address
    string    终端节点IPv6。
  connections.[N].vpcepDnsName
    string    终端节点内网域名。
  vpcepUpdateSwitch
    boolean    终端节点更新开关。
    - true： 开启终端节点。
    - false： 关闭终端节点。
  total_count
    integer    终端节点数量。
  vpcServiceName
    string    终端节点服务名称。
  permissions.[N].id
    string    permission的ID。
  permissions.[N].permission
    string    permission详情。
  permissions.[N].permission_type
    string    终端节点服务白名单类型。
  permissions.[N].created_at
    string    白名单的添加时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "created_at": "2021-09-17T08:00:07Z",
      "domain_id": "domainID",
      "id": "connectionsID",
      "maxSession": "3000",
      "specificationName": "default",
      "status": "accepted",
      "update_at": null
    }
  ],
  "total_count": 1,
  "vpcepUpdateSwitch": "false"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
