# UpdateScreenRecords

更新录屏全速上传详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/screen-records/{{record_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_id
    required    string    path    录屏记录UUID。
  --traffic_limit_type
    required    string    body    录屏限速类型
```

## 请求示例

```bash
hcloud Workspace UpdateScreenRecords --cli-profile=profileName --project_id=value --record_id=value --traffic_limit_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_code
    string    结果码
  result_desc
    string    结果信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result_code": "0",
  "result_desc": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
