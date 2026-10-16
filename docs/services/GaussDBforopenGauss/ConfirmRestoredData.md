# ConfirmRestoredData

确认备份恢复到目标实例的数据正常。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/confirm-restore-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ConfirmRestoredData --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id,可以通过接口查询任务信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "894bfb9e-c40c-4ea3-aea6-ef756e71e4ca"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
