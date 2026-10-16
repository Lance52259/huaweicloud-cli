# ShowResourceClusters

获取专属计算集群资源

- 云服务：DCC（DCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dcc/resource_clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_type
    optional    string    query    集群服务类型，取值范围：“ecs”或“bms”。
```

## 请求示例

```bash
hcloud DCC ShowResourceClusters --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dedicated_cluster.[N].project_id
    string    项目id
  dedicated_cluster.[N].availability_zone
    string    可用区
  dedicated_cluster.[N].host_total
    integer    主机数量
  dedicated_cluster.[N].host_type
    string    主机规格编码。
  dedicated_cluster.[N].service_type
    string    集群服务类型。
  dedicated_cluster.[N].host_properties.cpu_cores
    integer    核数。
  dedicated_cluster.[N].host_properties.memory_mb
    integer    内存。
  dedicated_cluster.[N].host_properties.cpu_speed
    string    主频。
  dedicated_cluster.[N].vcpus_used
    integer    已用vcpu个数。
  dedicated_cluster.[N].vcpus_total
    integer    总的vcpu个数。。
  dedicated_cluster.[N].memory_mb_used
    integer    已用内存。
  dedicated_cluster.[N].memory_mb_total
    integer    总内存。
  dedicated_cluster.[N].flavors.[N]
    array<string>    支持flavor列表
  dedicated_cluster.[N].instance_total
    integer    运行的计算实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
