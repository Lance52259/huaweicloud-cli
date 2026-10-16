# DeleteGraph2

删除一个图。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/graphs/{{graph_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --delete_eip
    optional    boolean    query    是否同时删除EIP。
  --keep_backup
    optional    boolean    query    删除图后是否保留备份，默认保留1个自动备份和2个手动备份。该查询参数为空时，表示不保留。
```

## 请求示例

```bash
hcloud GES DeleteGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    删除图任务ID。请求失败时字段为空。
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
  "error_code": "GES.7000",
  "error_msg": "The graph does not exist or has been deleted."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
