# UpdateEndpointServiceName

修改终端节点服务名称

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/name`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务ID
  --endpoint_service_name
    optional    string    body    终端节点服务名称
```

## 请求示例

```bash
hcloud VPCEP UpdateEndpointServiceName --cli-profile=profileName --project_id=value --vpc_endpoint_service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoint_service_name
    string    终端节点服务名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint_service_name": "br-abc-aaa1.obs_test.77e40857-03e9-45ee-a940-4bbb8cef72bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
