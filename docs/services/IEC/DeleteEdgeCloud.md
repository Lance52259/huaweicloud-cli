# DeleteEdgeCloud

删除边缘业务。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`DELETE /v1/edgeclouds/{{edgecloud_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --edgecloud_id
    required    string    path    边缘业务ID。
```

## 请求示例

```bash
hcloud IEC DeleteEdgeCloud --cli-profile=profileName --edgecloud_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    边缘任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "b85c0d8549b211eb8a8afa1640495574"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
