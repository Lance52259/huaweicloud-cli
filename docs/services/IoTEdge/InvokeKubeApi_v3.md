# InvokeKubeApi

转发k8s API。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clusters/{{cluster_id}}/api-proxy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Forward-Headers
    required    string    header    透传的API的header
  --X-Forward-Target
    required    string    header    透传的k8s的API，{method} {uri}?{query_param}
  --cluster_id
    required    string    path    边缘集群ID
```

## 请求示例

```bash
hcloud IoTEdge InvokeKubeApi/v3 --cli-profile=profileName --project_id=value --X-Forward-Headers=value --X-Forward-Target=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
