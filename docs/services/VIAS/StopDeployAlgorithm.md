# StopDeployAlgorithm

停止算法部署

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/algorithm/{{alg_id}}/deploy/stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alg_id
    required    string    path    算法ID
```

## 请求示例

```bash
hcloud VIAS StopDeployAlgorithm --cli-profile=profileName --project_id=value --alg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alg_id
    string    算法ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alg_id": "068ed4d8-077e-4ec9-aa19-bc******e925"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
