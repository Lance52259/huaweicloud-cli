# UpdateScrumPlanInProject

更新需求规划

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v3/plan/{{project_id}}/management/{{plan_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    plan_id
  --
    optional    string    body    -
```

## 请求示例

```bash
hcloud ProjectMan UpdateScrumPlanInProject --cli-profile=profileName --project_id=value --plan_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
