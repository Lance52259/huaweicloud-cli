# DeleteJobVersion

删除作业版本。删除一个作业版本，根据id删除对应作业版本，接口无返回体。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`DELETE /v1/workspaces/{{workspace_id}}/jobs/{{job_id}}/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    作业 ID
  --version_id
    required    string    path    作业版本ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud DataArtsFabric DeleteJobVersion --cli-profile=profileName --job_id=value --version_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
