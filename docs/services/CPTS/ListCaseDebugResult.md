# ListCaseDebugResult

查询用例调试记录列表

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/debug/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --author
    optional    string    query    用户的project_id
  --script_type
    optional    string    query    用例类型（枚举值，GO、JAVA）
  --test_suite_id
    optional    string    query    工程id
```

## 请求示例

```bash
hcloud CPTS ListCaseDebugResult --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  values.[N].name
    string    用例名
  values.[N].task_id
    string    任务ID
  values.[N].result
    string    用例调试结果
  values.[N].error
    string    用例错误信息
  values.[N].uri
    string    用例地址
  values.[N].exec_start
    string    用例执行开始时间
  values.[N].exec_finish
    string    用例执行完成时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "values": [
    {
      "error": null,
      "exec_finish": null,
      "exec_start": null,
      "name": "新建用例",
      "result": null,
      "task_id": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
      "uri": 45793
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
