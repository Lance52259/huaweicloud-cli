# ShowAdhocResult

获取adhoc查询结果

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries/{{query_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --query_id
    required    string    path    查询ID
  --workspace_id
    required    string    path    工作空间ID
  --batch
    required    integer    query    批次索引
```

## 请求示例

```bash
hcloud SecMaster ShowAdhocResult/v2 --cli-profile=profileName --project_id=value --query_id=value --workspace_id=value --batch=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  batch
    integer    获取数据的批次，为0则为第一次查询
  schema.[N].name
    string    字段名称
  schema.[N].logical_type
    object    字段类型
  schema.[N].alias
    string    字段别名
  datarows.[N].[N]
    array<string>    数据行，按照字段类型列表顺序排列
  datarows_upsert.[N].[N].kind
    string    数据类型
  datarows_upsert.[N].[N].fields.[N]
    array<string>    数据行
  total
    integer    统计分析结果总数
  size
    integer    返回的统计分析结果条数
  next
    integer    是否有下一批数据
  tips.error_code
    string    错误码
  tips.error_key
    string    错误键
  tips.module_name
    string    模块名称
  job_id
    string    UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batch": 0,
  "next": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
