# ListElbs

展示查询集群支持的elbv3负载均衡器

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/loadbalancers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待查询的集群ID。
```

## 请求示例

```bash
hcloud CSS ListElbs/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancers.[N].id
    string    负载均衡器ID。
  loadbalancers.[N].name
    string    负载均衡器名称。
  loadbalancers.[N].l7_flavor_id
    string    7层协议Id。
  loadbalancers.[N].ip_target_enable
    boolean    是否开启跨VPC后端。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancers": [
    {
      "id": "5d45faad-6cb3-479b-96b8-3e2de0cc6268",
      "ip_target_enable": true,
      "l7_flavor_id": "9c8c2425-e061-4bf8-ac65-cd1db92b18e1",
      "name": "elb-css"
    },
    {
      "id": "5d45faad-6cb3-479b-96b8-3e2de0cc6269",
      "ip_target_enable": true,
      "l7_flavor_id": "9c8c2425-e061-4bf8-ac65-cd1db92b18e1",
      "name": "elb-b832"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
