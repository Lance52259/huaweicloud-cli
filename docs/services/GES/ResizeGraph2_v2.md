# ResizeGraph2

变更图规格规格。
> 变更图规格以后所有索引（复合索引和全文索引）都需要重新创建。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/{{graph_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --resize.graph_size_type_index
    required    string    body    图规格类型，当前支持取值为"2","3","4","5"分别代表扩容成千万边、一亿边、十亿边、百亿边规格的图。
```

## 请求示例

```bash
hcloud GES ResizeGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value --resize.graph_size_type_index=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    变更图规格任务ID。请求失败时字段为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080816025a0a1016025a5a2700007"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8012",
  "error_msg": "graph [demo] is not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
