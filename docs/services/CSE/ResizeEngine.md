# ResizeEngine

变更微服务引擎规格。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"
  --engine_id
    required    string    path    引擎id
  --flavor
    required    string    body    变更的规格
  --inputs.{*}
    optional    string    body    变更的配置，覆盖组件bp的input参数
```

## 请求示例

1. 执行 `hcloud CSE ResizeEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ResizeEngine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flavor": "value",
    "inputs": {
      "{*}": "value"
    }
  },
  "path": {
    "engine_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSE ResizeEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    引擎id
  name
    string    引擎名字
  job_id
    integer    jobID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string",
  "job_id": 0,
  "name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
