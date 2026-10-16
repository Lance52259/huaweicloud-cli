# UpdateUserSetting

更新用户设置

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/users/{{user_id}}/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户id
  --operation
    required    string    body    -
  --settings.cpu_quota
    required    integer    body    作业的CPU资源配额，单位核
  --settings.job_quota
    required    integer    body    允许同时运行的作业数
  --settings.job_timeout
    required    integer    body    作业执行超时时长，单位天
  --settings.mem_quota
    required    integer    body    作业的内存资源配额，单位GB
  --settings.projects_per_user
    optional    integer    body    用户可创建项目数配额
```

## 请求示例

1. 执行 `hcloud eiHealth UpdateUserSetting/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UpdateUserSetting/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "operation": "value",
    "settings": {
      "cpu_quota": 1,
      "job_quota": 1,
      "job_timeout": 1,
      "mem_quota": 1,
      "projects_per_user": 1
    }
  },
  "path": {
    "project_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud eiHealth UpdateUserSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
