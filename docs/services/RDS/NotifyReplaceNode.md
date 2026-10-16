# NotifyReplaceNode

备机顶替只读节点。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replace-node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    只读实例ID。
  --instance_id
    required    string    body    只读实例ID。
  --node_id
    required    string    body    只读实例的节点ID。
  --replace_action
    required    string    body    替换动作，取值范围：
    REPLACE: 节点顶替
    REPLACE_ROLLBACK: 节点顶替回切
```

## 请求示例

1. 执行 `hcloud RDS NotifyReplaceNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS NotifyReplaceNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_id": "value",
    "node_id": "value",
    "replace_action": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS NotifyReplaceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "5a7a69c429aa41b8a565c9a4995afea0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
