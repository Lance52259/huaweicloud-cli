# ListParamsTemplateApplyHistory

查询参数模板应用记录。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/apply-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数组ID。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDB ListParamsTemplateApplyHistory --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    应用记录数量。
  histories.[N].target_id
    string    应用实例ID。
  histories.[N].target_name
    string    应用实例名称。
  histories.[N].apply_result
    string    应用结果。
  histories.[N].applied_at
    number    应用时间。
  histories.[N].error_code
    string    错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "appliedAt": 1712246191000,
      "applyResult": "SUCCESS",
      "errorCode": "",
      "targetId": "06789bdfbe414d78b9cef1b79d7d9680in07",
      "targetName": "gauss-11"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
