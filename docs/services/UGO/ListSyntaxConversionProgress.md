# ListSyntaxConversionProgress

查询语法转换的进度。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/syntax-conversion-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_project_id
    required    string    path    迁移项目ID。
```

## 请求示例

```bash
hcloud UGO ListSyntaxConversionProgress --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_objects_count
    integer    对象总数。
  completed_objects_count
    integer    完成语法转换的对象数量。
  objects_list.[N].object_type
    string    对象类型。
  objects_list.[N].total_count
    integer    该类型对象的总数。
  objects_list.[N].succeed_count
    integer    成功的对象数量。
  objects_list.[N].failed_count
    integer    失败的对象数量。
  objects_list.[N].ignored_count
    integer    忽略的对象数量。
  objects_list.[N].manual_count
    integer    手动操作的对象数量。
  objects_list.[N].success_rate
    string    成功率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "completed_objects_count": 11,
  "objects_list": [
    {
      "failed_count": 0,
      "ignored_count": 0,
      "manual_count": 0,
      "object_type": "FUNCTION",
      "succeed_count": 6,
      "success_rate": "100.00%",
      "total_count": 6
    },
    {
      "failed_count": 2,
      "ignored_count": 0,
      "manual_count": 0,
      "object_type": "GRANT",
      "succeed_count": 3,
      "success_rate": "60.00%",
      "total_count": 5
    }
  ],
  "total_objects_count": 11
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
