# ShowProjectSuccessRate

获取指定项目的应用部署成功率。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/metrics/success-rate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_date
    required    string    query    部署应用开始时间范围的右边界（包含），格式yyyy-MM-dd 。最大时间范围为1年。
  --start_date
    required    string    query    部署应用开始时间范围的左边界（包含），格式yyyy-MM-dd
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowProjectSuccessRate --cli-profile=profileName --project_id=value --end_date=value --start_date=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_rate
    string    成功率
  project_id
    string    项目id
  project_name
    string    项目名称
  start_date
    string    应用部署开始时间范围的左边界（包含），格式yyyy-MM-dd
  end_date
    string    应用部署开始时间范围的右边界（包含），格式yyyy-MM-dd
  task_count
    integer    查询到的应用数
  record_count
    integer    查询到的应用部署记录数
  success_record_count
    integer    成功的应用部署记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_date": "2022-10-26",
  "project_id": "89931e210b214b5892ea833712f0f5e0",
  "project_name": "Happy",
  "record_count": 44,
  "start_date": "2022-01-01",
  "success_rate": "34.09",
  "success_record_count": 15,
  "task_count": 8
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
