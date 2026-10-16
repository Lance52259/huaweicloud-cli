# CreateCase

创建用例（旧版）

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/task-cases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    名称
  --task_id
    required    integer    body    所属任务id
  --type
    required    integer    body    type（0-常规用例，1-视频流用例，2-预制用例）
```

## 请求示例

```bash
hcloud CPTS CreateCase --cli-profile=profileName --project_id=value --name=value --task_id=1 --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  code
    string    响应码
  json.task_case_id
    integer    用例id
  message
    string    响应消息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": {
    "task_case_id": 213142
  },
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
