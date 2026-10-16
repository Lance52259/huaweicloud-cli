# DeleteDeployTask

根据部署任务id删除应用。该接口于2024年09月30日后不再维护，推荐使用新版DeleteApplication接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`DELETE /v2/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    部署任务id
```

## 请求示例

```bash
hcloud CodeArtsDeploy DeleteDeployTask --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    部署任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "b024060ac00749178e72713ae82b0da2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
