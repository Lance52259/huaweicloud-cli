# DeleteEndpoint

删除终端节点。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`DELETE /v1/endpoint-groups/{{endpoint_group_id}}/endpoints/{{endpoint_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_group_id
    required    string    path    终端节点组ID。
  --endpoint_id
    required    string    path    终端节点ID。
```

## 请求示例

```bash
hcloud GA DeleteEndpoint --cli-profile=profileName --endpoint_group_id=value --endpoint_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
